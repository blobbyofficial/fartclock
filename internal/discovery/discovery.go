package discovery

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/blobbyofficial/fartclock/internal/config"
)

const DiscoveryQuery = "FARTCLOCK_DISCOVER/1"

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
	ID       string `json:"id"`
	Name     string `json:"name"`
	Host     string `json:"host"`
	HTTPPort int    `json:"httpPort"`
	Version  string `json:"version"`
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
			_, _ = conn.WriteToUDP(query, &net.UDPAddr{IP: bcast, Port: config.DiscoveryPort})
		}
	}
	_ = conn.SetReadDeadline(time.Now().Add(timeout))
	seen := map[string]Advertisement{}
	buf := make([]byte, 2048)
	for {
		n, from, err := conn.ReadFromUDP(buf)
		if err != nil {
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				break
			}
			return nil, err
		}
		if !isLocalSource(from.IP) {
			continue
		}
		var a Advertisement
		if json.Unmarshal(buf[:n], &a) != nil || a.HTTPPort < 1024 || a.HTTPPort > 65535 || a.ID == "" || len(a.ID) > 128 || len(a.Name) > 255 {
			continue
		}
		a.Host = from.IP.String()
		seen[a.ID] = a
	}
	out := make([]Advertisement, 0, len(seen))
	for _, a := range seen {
		out = append(out, a)
	}
	return out, nil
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
				answerIP := localAddresses[0].ip
				for _, candidate := range localAddresses {
					if candidate.subnet.Contains(from.IP) {
						answerIP = candidate.ip
						break
					}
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
	if len(query) < 17 {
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

func prefersUnicastReply(query []byte) bool {
	if len(query) < 17 || binary.BigEndian.Uint16(query[4:6]) != 1 {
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
			if off >= len(msg) {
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
