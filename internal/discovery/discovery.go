package discovery

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/blobbyofficial/fartclock/internal/config"
)

const (
	DiscoveryQuery = "FARTCLOCK_DISCOVER/1"
	maxDiscoveredHosts = 128
)

// HostnameForID creates a stable, per-installation mDNS name. A unique name
// avoids two FartClock computers answering for the same fartclock.local host.
func HostnameForID(id string) string {
	var label strings.Builder
	for _, r := range strings.ToLower(id) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			label.WriteRune(r)
		}
		if label.Len() >= 12 {
			break
		}
	}
	if label.Len() == 0 {
		label.WriteString("default")
	}
	return "fartclock-" + label.String() + ".local"
}

type interfaceAddress struct {
	ip     net.IP
	subnet *net.IPNet
}

type Advertisement struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Host           string `json:"host"`
	HTTPPort       int    `json:"httpPort"`
	HTTPSPort      int    `json:"httpsPort,omitempty"`
	TLSName        string `json:"tlsName,omitempty"`
	TLSFingerprint string `json:"tlsFingerprint,omitempty"`
	Version        string `json:"version"`
}

func StartUDPResponder(ctx context.Context, a Advertisement) error {
	addr := &net.UDPAddr{IP: net.IPv4zero, Port: config.DiscoveryPort}
	conn, err := net.ListenUDP("udp4", addr)
	if err != nil {
		return fmt.Errorf("listen for LAN discovery: %w", err)
	}
	go func() { <-ctx.Done(); _ = conn.Close() }()
	go func() {
		defer conn.Close()
		buf := make([]byte, 512)
		for {
			n, from, err := conn.ReadFromUDP(buf)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				return
			}
			if strings.TrimSpace(string(buf[:n])) != DiscoveryQuery || !isLocalSource(from.IP) {
				continue
			}
			payload, _ := json.Marshal(a)
			_, _ = conn.WriteToUDP(payload, from)
		}
	}()
	return nil
}

type discoveryEntry struct {
	advertisement Advertisement
	source        net.IP
}

func Discover(timeout time.Duration) ([]Advertisement, error) {
	if timeout <= 0 {
		timeout = 1200 * time.Millisecond
	}
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: 0})
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	if err := conn.SetWriteBuffer(1024); err != nil {
		return nil, err
	}
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	query := []byte(DiscoveryQuery)
	targetCount, sentCount := 0, 0
	var firstSendError error
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, raw := range addrs {
			ip, network, err := net.ParseCIDR(raw.String())
			if err != nil {
				continue
			}
			v4 := ip.To4()
			if v4 == nil {
				continue
			}
			mask := net.IP(network.Mask).To4()
			if mask == nil {
				continue
			}
			bcast := make(net.IP, 4)
			for i := 0; i < 4; i++ {
				bcast[i] = v4[i] | ^mask[i]
			}
			targetCount++
			if _, err := conn.WriteToUDP(query, &net.UDPAddr{IP: bcast, Port: config.DiscoveryPort}); err != nil {
				if firstSendError == nil {
					firstSendError = err
				}
				continue
			}
			sentCount++
		}
	}
	if targetCount == 0 {
		return nil, errors.New("no active IPv4 network interfaces are available for FartClock discovery")
	}
	if sentCount == 0 {
		return nil, fmt.Errorf("could not send discovery queries on any active IPv4 interface: %w", firstSendError)
	}
	if err := conn.SetReadDeadline(time.Now().Add(timeout)); err != nil {
		return nil, fmt.Errorf("set discovery timeout: %w", err)
	}
	seen := make(map[string]discoveryEntry)
	conflicted := make(map[string]struct{})
	buf := make([]byte, 2048)
	for {
		n, from, err := conn.ReadFromUDP(buf)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				break
			}
			return nil, err
		}
		if !isDiscoveryResponder(from) {
			continue
		}
		ad, ok := decodeAdvertisement(buf[:n], from.IP)
		if !ok {
			continue
		}
		recordAdvertisement(seen, conflicted, ad, from.IP)
	}
	out := make([]Advertisement, 0, len(seen))
	for _, entry := range seen {
		out = append(out, entry.advertisement)
	}
	sortAdvertisements(out)
	return out, nil
}

func sortAdvertisements(advertisements []Advertisement) {
	sort.Slice(advertisements, func(i, j int) bool {
		left, right := strings.ToLower(advertisements[i].Name), strings.ToLower(advertisements[j].Name)
		if left != right {
			return left < right
		}
		if advertisements[i].ID != advertisements[j].ID {
			return advertisements[i].ID < advertisements[j].ID
		}
		return advertisements[i].Host < advertisements[j].Host
	})
}

func isDiscoveryResponder(source *net.UDPAddr) bool {
	return source != nil && source.Port == config.DiscoveryPort && isLocalSource(source.IP)
}

func decodeAdvertisement(payload []byte, source net.IP) (Advertisement, bool) {
	if !isLocalSource(source) {
		return Advertisement{}, false
	}
	var ad Advertisement
	if err := json.Unmarshal(payload, &ad); err != nil {
		return Advertisement{}, false
	}
	if !validDiscoveryID(ad.ID) || ad.HTTPPort < 1024 || ad.HTTPPort > 65535 ||
		!validDiscoveryText(ad.Name, 64, true) || !validDiscoveryText(ad.Version, 64, false) {
		return Advertisement{}, false
	}
	if ad.HTTPSPort != 0 {
		if ad.HTTPSPort < 1024 || ad.HTTPSPort > 65535 || ad.HTTPSPort == ad.HTTPPort ||
			ad.TLSName != HostnameForID(ad.ID) || len(ad.TLSFingerprint) != 64 {
			return Advertisement{}, false
		}
		if _, err := hex.DecodeString(ad.TLSFingerprint); err != nil {
			return Advertisement{}, false
		}
	} else if ad.TLSName != "" || ad.TLSFingerprint != "" {
		return Advertisement{}, false
	}
	ad.Name = strings.TrimSpace(ad.Name)
	if ad.Name == "" {
		ad.Name = "FartClock host"
	}
	// Never trust an address advertised inside the payload. Use the IP source
	// of the UDP datagram, which is independently checked against local
	// interfaces, and let the HTTP Host validation check it again.
	ad.Host = source.String()
	return ad, true
}

func validDiscoveryID(id string) bool {
	if len(id) == 0 || len(id) > 128 {
		return false
	}
	for _, r := range id {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') ||
			(r >= '0' && r <= '9') || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

func validDiscoveryText(value string, maxRunes int, allowEmpty bool) bool {
	if !allowEmpty && value == "" {
		return false
	}
	if len([]rune(value)) > maxRunes {
		return false
	}
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return false
		}
	}
	return true
}

func discoveryKey(id string, source net.IP) string {
	return id + "\x00" + source.String()
}

func recordAdvertisement(seen map[string]discoveryEntry, conflicted map[string]struct{}, ad Advertisement, source net.IP) {
	key := discoveryKey(ad.ID, source)
	if _, isConflicted := conflicted[key]; isConflicted {
		return
	}
	if _, exists := seen[key]; !exists && len(seen)+len(conflicted) >= maxDiscoveredHosts {
		return
	}
	if previous, exists := seen[key]; exists {
		if previous.advertisement != ad {
			delete(seen, key)
			conflicted[key] = struct{}{}
		}
		return
	}
	// A host with multiple active network adapters can legitimately answer
	// from more than one source IP. Keep those addresses independently so
	// Finder users can select the route that actually works.
	seen[key] = discoveryEntry{advertisement: ad, source: append(net.IP(nil), source...)}
}

// StartMDNS answers A-record queries for the installation's stable .local name.
// This lets phones and computers use a saved browser URL without a browser-side
// UDP scanner. It deliberately implements only the small DNS subset needed here.
func StartMDNS(ctx context.Context, name string) error {
	if name == "" {
		name = config.MDNSHostname
	}
	interfaces, err := net.Interfaces()
	if err != nil {
		return err
	}
	type listener struct {
		conn      *net.UDPConn
		addresses []interfaceAddress
	}
	listeners := []listener{}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		ifaceAddresses := ipv4AddressesForInterface(iface)
		if len(ifaceAddresses) == 0 {
			continue
		}
		group := &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: 5353}
		conn, err := net.ListenMulticastUDP("udp4", &iface, group)
		if err != nil {
			continue
		}
		listeners = append(listeners, listener{conn: conn, addresses: ifaceAddresses})
	}
	if len(listeners) == 0 {
		return errors.New("could not join the local mDNS multicast group on any active network interface")
	}
	var wg sync.WaitGroup
	for _, entry := range listeners {
		conn, addresses := entry.conn, entry.addresses
		wg.Add(1)
		go func(c *net.UDPConn, localAddresses []interfaceAddress) {
			defer wg.Done()
			defer c.Close()
			buf := make([]byte, 1500)
			for {
				n, from, err := c.ReadFromUDP(buf)
				if err != nil {
					return
				}
				answerIP, localSource := interfaceAnswerAddress(localAddresses, from.IP)
				if !localSource {
					continue
				}
				response, ok := answerARecordWithIP(buf[:n], name, answerIP)
				if !ok {
					continue
				}
				// QU questions (or legacy clients using an ephemeral source port)
				// request a unicast reply. Ordinary mDNS questions must receive a
				// multicast response so the system resolver can cache the answer.
				if prefersUnicastReply(buf[:n]) || from.Port != 5353 {
					_, _ = c.WriteToUDP(response, from)
				} else {
					_, _ = c.WriteToUDP(response, &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: 5353})
				}
			}
		}(conn, addresses)
	}
	go func() {
		<-ctx.Done()
		for _, entry := range listeners {
			_ = entry.conn.Close()
		}
		wg.Wait()
	}()
	return nil
}

func answerARecord(query []byte, hostname string) ([]byte, bool) {
	ips, _ := localIPv4s()
	if len(ips) == 0 {
		return nil, false
	}
	return answerARecordWithIP(query, hostname, ips[0])
}

func answerARecordWithIP(query []byte, hostname string, answerIP net.IP) ([]byte, bool) {
	if !isStandardDNSQuestion(query) {
		return nil, false
	}
	qd := int(binary.BigEndian.Uint16(query[4:6]))
	if qd != 1 {
		return nil, false
	}
	pos := 12
	for i := 0; i < qd; i++ {
		name, next, ok := readDNSName(query, pos)
		if !ok || next+4 > len(query) {
			return nil, false
		}
		typ := binary.BigEndian.Uint16(query[next : next+2])
		class := binary.BigEndian.Uint16(query[next+2:next+4]) & 0x7fff
		pos = next + 4
		if strings.EqualFold(strings.TrimSuffix(name, "."), strings.TrimSuffix(hostname, ".")) && typ == 1 && class == 1 {
			if answerIP == nil || answerIP.To4() == nil {
				return nil, false
			}
			// mDNS response with copied question and one A-record answer.
			resp := make([]byte, 12)
			copy(resp[:2], query[:2])
			binary.BigEndian.PutUint16(resp[2:4], 0x8400)
			binary.BigEndian.PutUint16(resp[4:6], 1)
			binary.BigEndian.PutUint16(resp[6:8], 1)
			resp = append(resp, query[12:pos]...)
			resp = append(resp, 0xc0, 0x0c)    // name pointer to question name
			resp = append(resp, 0, 1, 0x80, 1) // A, IN, cache-flush for this unique host record
			resp = append(resp, 0, 0, 0, 120)  // TTL
			resp = append(resp, 0, 4)
			resp = append(resp, answerIP.To4()...)
			return resp, true
		}
	}
	return nil, false
}

func isStandardDNSQuestion(query []byte) bool {
	if len(query) < 17 {
		return false
	}
	flags := binary.BigEndian.Uint16(query[2:4])
	// mDNS queries have QR=0 and the standard query opcode. A response or
	// unsupported opcode must never be reflected back as an answer.
	if flags&0x8000 != 0 || flags&0x7800 != 0 {
		return false
	}
	return binary.BigEndian.Uint16(query[4:6]) == 1
}

func prefersUnicastReply(query []byte) bool {
	if !isStandardDNSQuestion(query) {
		return false
	}
	_, next, ok := readDNSName(query, 12)
	if !ok || next+4 > len(query) {
		return false
	}
	class := binary.BigEndian.Uint16(query[next+2 : next+4])
	return class&0x8000 != 0
}

func readDNSName(msg []byte, start int) (string, int, bool) {
	pos := start
	labels := []string{}
	consumed := 0
	jumped := false
	hops := 0
	nameLength := 0
	for pos < len(msg) {
		l := int(msg[pos])
		if l == 0 {
			if !jumped {
				consumed = pos + 1
			}
			return strings.Join(labels, ".") + ".", consumed, true
		}
		if l&0xc0 == 0xc0 {
			if pos+1 >= len(msg) || hops > 8 {
				return "", 0, false
			}
			off := ((l & 0x3f) << 8) | int(msg[pos+1])
			// DNS compression pointers must refer to an earlier byte offset.
			if off >= pos || off >= len(msg) {
				return "", 0, false
			}
			if !jumped {
				consumed = pos + 2
				jumped = true
			}
			pos = off
			hops++
			continue
		}
		if l > 63 || pos+1+l > len(msg) {
			return "", 0, false
		}
		nameLength += l + 1
		if nameLength+1 > 255 {
			return "", 0, false
		}
		labels = append(labels, string(msg[pos+1:pos+1+l]))
		pos += 1 + l
		if !jumped {
			consumed = pos
		}
	}
	return "", 0, false
}

func isLocalSource(remote net.IP) bool {
	if remote == nil || remote.To4() == nil {
		return false
	}
	if remote.IsLoopback() || remote.IsLinkLocalUnicast() {
		return true
	}
	interfaces, err := net.Interfaces()
	if err != nil {
		return false
	}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, addr := range addrs {
			_, subnet, parseErr := net.ParseCIDR(addr.String())
			if parseErr == nil && subnet.Contains(remote) {
				return true
			}
		}
	}
	return false
}

func interfaceAnswerAddress(localAddresses []interfaceAddress, source net.IP) (net.IP, bool) {
	for _, candidate := range localAddresses {
		if candidate.subnet != nil && candidate.subnet.Contains(source) {
			return candidate.ip, true
		}
	}
	return nil, false
}

func ipv4AddressesForInterface(iface net.Interface) []interfaceAddress {
	addrs, _ := iface.Addrs()
	out := []interfaceAddress{}
	for _, raw := range addrs {
		ip, subnet, err := net.ParseCIDR(raw.String())
		if err == nil && ip.To4() != nil {
			out = append(out, interfaceAddress{ip: ip.To4(), subnet: subnet})
		}
	}
	return out
}

func localIPv4s() ([]net.IP, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}
	out := []net.IP{}
	for _, i := range ifaces {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			ip, _, e := net.ParseCIDR(a.String())
			if e == nil && ip.To4() != nil {
				out = append(out, ip.To4())
			}
		}
	}
	return out, nil
}
