package discovery

import (
	"encoding/binary"
	"encoding/json"
	"net"
	"strings"
	"testing"

	"github.com/blobbyofficial/fartclock/internal/config"
)

func TestAnswerARecord(t *testing.T) {
	q := make([]byte, 12)
	binary.BigEndian.PutUint16(q[4:6], 1)
	q = append(q, 9, 'f', 'a', 'r', 't', 'c', 'l', 'o', 'c', 'k', 5, 'l', 'o', 'c', 'a', 'l', 0, 0, 1, 0, 1)
	// Function uses a local interface address; environments without one may skip.
	resp, ok := answerARecord(q, "fartclock.local")
	if !ok {
		t.Skip("no active IPv4 network interface for mDNS test")
	}
	if binary.BigEndian.Uint16(resp[2:4]) != 0x8400 {
		t.Fatal("missing authoritative response flags")
	}
	if binary.BigEndian.Uint16(resp[6:8]) != 1 {
		t.Fatal("expected one answer")
	}
}

func TestReadDNSName(t *testing.T) {
	q := []byte{3, 'f', 'o', 'o', 5, 'l', 'o', 'c', 'a', 'l', 0, 0, 1, 0, 1}
	name, next, ok := readDNSName(q, 0)
	if !ok || name != "foo.local." || next != 11 {
		t.Fatalf("got %q %d %v", name, next, ok)
	}
}

func TestMDNSAnswerUsesRequestedAddress(t *testing.T) {
	q := make([]byte, 12)
	binary.BigEndian.PutUint16(q[4:6], 1)
	q = append(q, 9, 'f', 'a', 'r', 't', 'c', 'l', 'o', 'c', 'k', 5, 'l', 'o', 'c', 'a', 'l', 0, 0, 1, 0, 1)
	ip := net.IPv4(192, 168, 50, 24)
	resp, ok := answerARecordWithIP(q, "fartclock.local", ip)
	if !ok {
		t.Fatal("expected an A-record response")
	}
	if got := net.IP(resp[len(resp)-4:]); !got.Equal(ip) {
		t.Fatalf("answer IP=%s want %s", got, ip)
	}
	if class := binary.BigEndian.Uint16(resp[len(resp)-12 : len(resp)-10]); class != 0x8001 {
		t.Fatalf("mDNS unique A record class=%#x, want cache-flush IN (0x8001)", class)
	}
	if prefersUnicastReply(q) {
		t.Fatal("QM query should not request a unicast reply")
	}
	// Set the QU bit in the question class.
	q[len(q)-2] |= 0x80
	if !prefersUnicastReply(q) {
		t.Fatal("QU query was not identified as unicast-preferred")
	}
}

func TestHostnameForIDProducesDNSLabelSafeNames(t *testing.T) {
	for _, id := range []string{"AABBCCDDEEFF0011", "aabb-ccdd-eeff-0011", "@@@"} {
		name := HostnameForID(id)
		if len(name) > 63 || !strings.HasSuffix(name, ".local") || strings.ContainsAny(name, " _/:\\") {
			t.Fatalf("invalid mDNS name generated from %q: %q", id, name)
		}
	}
}

func TestDiscoverySourceMustBeOnLocalSubnet(t *testing.T) {
	if !isLocalSource(net.ParseIP("127.0.0.1")) {
		t.Fatal("loopback should be accepted for local testing")
	}
	if isLocalSource(net.ParseIP("203.0.113.17")) {
		t.Fatal("unrelated public source address should be rejected")
	}
	if isLocalSource(net.ParseIP("2001:db8::1")) {
		t.Fatal("IPv6 source should not be accepted by the IPv4 discovery listener")
	}
}

func TestHostnameForIDIsStableAndUniquePerID(t *testing.T) {
	a := HostnameForID("0123456789abcdef")
	b := HostnameForID("fedcba9876543210")
	if a != "fartclock-0123456789ab.local" {
		t.Fatalf("unexpected hostname %q", a)
	}
	if a == b {
		t.Fatalf("different persistent IDs produced the same hostname %q", a)
	}
	if got := HostnameForID("---"); got != "fartclock-default.local" {
		t.Fatalf("empty sanitized ID hostname=%q", got)
	}
}


func TestDecodeAdvertisementUsesValidatedPacketSource(t *testing.T) {
	payload, err := json.Marshal(Advertisement{
		ID: "0123456789abcdef01234567", Name: "Office PC",
		Host: "203.0.113.99", HTTPPort: config.DefaultHTTPPort, Version: "0.1.0",
	})
	if err != nil {
		t.Fatal(err)
	}
	ad, ok := decodeAdvertisement(payload, net.ParseIP("127.0.0.1"))
	if !ok {
		t.Fatal("valid local advertisement was rejected")
	}
	if ad.Host != "127.0.0.1" {
		t.Fatalf("advertisement host=%q; payload host must be ignored in favour of packet source", ad.Host)
	}
	if _, ok := decodeAdvertisement(payload, net.ParseIP("203.0.113.17")); ok {
		t.Fatal("advertisement from an unrelated source should be rejected")
	}
}

func TestDecodeAdvertisementRejectsUnsafeFields(t *testing.T) {
	cases := []struct {
		name string
		edit func(*Advertisement)
	}{
		{"invalid dashboard port", func(a *Advertisement) { a.HTTPPort = 1023 }},
		{"empty identity", func(a *Advertisement) { a.ID = "" }},
		{"unsafe identity", func(a *Advertisement) { a.ID = "../host" }},
		{"line break in host name", func(a *Advertisement) { a.Name = "Office\nInjected row" }},
		{"overlong host name", func(a *Advertisement) { a.Name = strings.Repeat("x", 65) }},
		{"control character in version", func(a *Advertisement) { a.Version = "1.0\x00evil" }},
		{"overlong version", func(a *Advertisement) { a.Version = strings.Repeat("v", 65) }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			ad := Advertisement{ID: "0123456789abcdef01234567", Name: "Office PC", HTTPPort: config.DefaultHTTPPort, Version: "0.1.0"}
			test.edit(&ad)
			payload, err := json.Marshal(ad)
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := decodeAdvertisement(payload, net.ParseIP("127.0.0.1")); ok {
				t.Fatal("unsafe discovery advertisement was accepted")
			}
		})
	}
}

func TestDecodeAdvertisementAcceptsValidatedTLSIdentity(t *testing.T) {
	ad := Advertisement{
		ID: "0123456789abcdef01234567", Name: "Office PC",
		HTTPPort: config.DefaultHTTPPort, HTTPSPort: config.DefaultHTTPSPort,
		TLSName: HostnameForID("0123456789abcdef01234567"),
		TLSFingerprint: strings.Repeat("a", 64), Version: "0.1.0",
	}
	payload, err := json.Marshal(ad)
	if err != nil {
		t.Fatal(err)
	}
	decoded, ok := decodeAdvertisement(payload, net.ParseIP("127.0.0.1"))
	if !ok {
		t.Fatal("valid TLS advertisement was rejected")
	}
	if decoded.HTTPSPort != config.DefaultHTTPSPort || decoded.TLSName != ad.TLSName ||
		!strings.EqualFold(decoded.TLSFingerprint, ad.TLSFingerprint) {
		t.Fatalf("TLS identity was not preserved: %#v", decoded)
	}
	if decoded.Host != "127.0.0.1" {
		t.Fatalf("host address=%q; expected validated UDP source IP", decoded.Host)
	}
}

func TestDecodeAdvertisementRejectsInvalidTLSIdentity(t *testing.T) {
	cases := []struct {
		name string
		edit func(*Advertisement)
	}{
		{"TLS port out of range", func(a *Advertisement) { a.HTTPSPort = 1023 }},
		{"TLS port collides with HTTP", func(a *Advertisement) { a.HTTPSPort = a.HTTPPort }},
		{"wrong TLS name", func(a *Advertisement) { a.TLSName = "attacker.local" }},
		{"short fingerprint", func(a *Advertisement) { a.TLSFingerprint = "abcd" }},
		{"non-hex fingerprint", func(a *Advertisement) { a.TLSFingerprint = strings.Repeat("z", 64) }},
		{"TLS metadata without HTTPS port", func(a *Advertisement) { a.HTTPSPort = 0 }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			ad := Advertisement{
				ID: "0123456789abcdef01234567", Name: "Office PC",
				HTTPPort: config.DefaultHTTPPort, HTTPSPort: config.DefaultHTTPSPort,
				TLSName: HostnameForID("0123456789abcdef01234567"),
				TLSFingerprint: strings.Repeat("a", 64), Version: "0.1.0",
			}
			test.edit(&ad)
			payload, err := json.Marshal(ad)
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := decodeAdvertisement(payload, net.ParseIP("192.168.1.20")); ok {
				t.Fatal("invalid TLS advertisement was accepted")
			}
		})
	}
}

func TestRecordAdvertisementDropsConflictingPayloadFromSameSource(t *testing.T) {
	ad := Advertisement{ID: "same-host", Name: "Office PC", Host: "127.0.0.1", HTTPPort: config.DefaultHTTPPort, Version: "0.1.0"}
	source := net.ParseIP("127.0.0.1")
	key := discoveryKey(ad.ID, source)
	seen := make(map[string]discoveryEntry)
	conflicted := make(map[string]struct{})
	recordAdvertisement(seen, conflicted, ad, source)
	if len(seen) != 1 {
		t.Fatalf("first advertisement was not recorded: %#v", seen)
	}
	spoofed := ad
	spoofed.Name = "Different host name"
	recordAdvertisement(seen, conflicted, spoofed, source)
	if _, ok := seen[key]; ok {
		t.Fatal("conflicting payload from the same source should be removed")
	}
	if _, ok := conflicted[key]; !ok {
		t.Fatal("conflicting advertisement was not marked unusable")
	}
	// A third packet cannot reclaim the already-conflicted source identity.
	recordAdvertisement(seen, conflicted, ad, source)
	if len(seen) != 0 {
		t.Fatal("a conflicted source identity was accepted again")
	}
}

func TestRecordAdvertisementKeepsMultiInterfaceAddresses(t *testing.T) {
	ad := Advertisement{ID: "same-host", Name: "Office PC", Host: "192.168.1.10", HTTPPort: config.DefaultHTTPPort, Version: "0.1.0"}
	seen := make(map[string]discoveryEntry)
	conflicted := make(map[string]struct{})
	recordAdvertisement(seen, conflicted, ad, net.ParseIP("192.168.1.10"))
	second := ad
	second.Host = "192.168.50.10"
	recordAdvertisement(seen, conflicted, second, net.ParseIP("192.168.50.10"))
	if len(seen) != 2 || len(conflicted) != 0 {
		t.Fatalf("same installation responding on two interfaces should keep both routes; seen=%d conflicted=%d", len(seen), len(conflicted))
	}
}

func TestRecordAdvertisementIgnoresIdenticalRepeat(t *testing.T) {
	ad := Advertisement{ID: "same-host", Name: "Office PC", Host: "127.0.0.1", HTTPPort: config.DefaultHTTPPort, Version: "0.1.0"}
	seen := make(map[string]discoveryEntry)
	conflicted := make(map[string]struct{})
	source := net.ParseIP("127.0.0.1")
	recordAdvertisement(seen, conflicted, ad, source)
	recordAdvertisement(seen, conflicted, ad, source)
	if len(seen) != 1 || len(conflicted) != 0 {
		t.Fatalf("identical repeat should not create ambiguity: seen=%d conflicted=%d", len(seen), len(conflicted))
	}
}

func TestMDNSDoesNotAnswerDNSResponsesOrUnsupportedOpcodes(t *testing.T) {
	query := make([]byte, 12)
	binary.BigEndian.PutUint16(query[4:6], 1)
	query = append(query, 9, 'f', 'a', 'r', 't', 'c', 'l', 'o', 'c', 'k', 5, 'l', 'o', 'c', 'a', 'l', 0, 0, 1, 0, 1)
	ip := net.IPv4(127, 0, 0, 1)

	response := append([]byte(nil), query...)
	response[2] = 0x80 // QR=1: this is a response, not a query.
	if _, ok := answerARecordWithIP(response, "fartclock.local", ip); ok {
		t.Fatal("mDNS responder must not answer a DNS response packet")
	}
	unsupported := append([]byte(nil), query...)
	unsupported[2] = 0x08 // Non-standard opcode.
	if _, ok := answerARecordWithIP(unsupported, "fartclock.local", ip); ok {
		t.Fatal("mDNS responder must ignore unsupported DNS opcodes")
	}
}

func TestReadDNSNameRejectsPointerLoopsAndOverlongNames(t *testing.T) {
	if _, _, ok := readDNSName([]byte{0xc0, 0x00}, 0); ok {
		t.Fatal("self-referential DNS compression pointer should be rejected")
	}
	overlong := []byte{}
	for i := 0; i < 4; i++ {
		overlong = append(overlong, 63)
		overlong = append(overlong, []byte(strings.Repeat("x", 63))...)
	}
	overlong = append(overlong, 0)
	if _, _, ok := readDNSName(overlong, 0); ok {
		t.Fatal("DNS name longer than 255 octets should be rejected")
	}
}


func TestMDNSOnlyAnswersSourcesOnTheReceivingInterfaceSubnet(t *testing.T) {
	localAddresses := []interfaceAddress{
		{ip: net.ParseIP("192.168.1.10").To4(), subnet: &net.IPNet{IP: net.ParseIP("192.168.1.0").To4(), Mask: net.CIDRMask(24, 32)}},
		{ip: net.ParseIP("192.168.50.10").To4(), subnet: &net.IPNet{IP: net.ParseIP("192.168.50.0").To4(), Mask: net.CIDRMask(24, 32)}},
	}
	if got, ok := interfaceAnswerAddress(localAddresses, net.ParseIP("192.168.50.25")); !ok || !got.Equal(net.ParseIP("192.168.50.10")) {
		t.Fatalf("wrong mDNS answer address for second interface: %v, %v", got, ok)
	}
	if got, ok := interfaceAnswerAddress(localAddresses, net.ParseIP("203.0.113.25")); ok || got != nil {
		t.Fatalf("off-subnet mDNS source was accepted: %v, %v", got, ok)
	}
}


func TestSortAdvertisementsOrdersSameHostInterfacesDeterministically(t *testing.T) {
	items := []Advertisement{
		{ID: "same-host", Name: "Office PC", Host: "192.168.50.10"},
		{ID: "other-host", Name: "Office PC", Host: "192.168.1.10"},
		{ID: "same-host", Name: "Office PC", Host: "192.168.1.10"},
		{ID: "alpha", Name: "Alpha PC", Host: "192.168.1.20"},
	}
	sortAdvertisements(items)
	got := []string{
		items[0].Name + "|" + items[0].ID + "|" + items[0].Host,
		items[1].Name + "|" + items[1].ID + "|" + items[1].Host,
		items[2].Name + "|" + items[2].ID + "|" + items[2].Host,
		items[3].Name + "|" + items[3].ID + "|" + items[3].Host,
	}
	want := []string{
		"Alpha PC|alpha|192.168.1.20",
		"Office PC|other-host|192.168.1.10",
		"Office PC|same-host|192.168.1.10",
		"Office PC|same-host|192.168.50.10",
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("sorted item %d=%q, want %q (all=%v)", i, got[i], want[i], got)
		}
	}
}


func TestDiscoveryResponderMustUseExpectedPortAndLocalAddress(t *testing.T) {
	local := &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: config.DiscoveryPort}
	if !isDiscoveryResponder(local) {
		t.Fatal("FartClock discovery responder on the expected local port was rejected")
	}
	wrongPort := &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: config.DiscoveryPort + 1}
	if isDiscoveryResponder(wrongPort) {
		t.Fatal("local UDP packet from an unrelated source port was accepted as a FartClock host")
	}
	remote := &net.UDPAddr{IP: net.ParseIP("203.0.113.20"), Port: config.DiscoveryPort}
	if isDiscoveryResponder(remote) {
		t.Fatal("discovery response from an off-subnet IP was accepted")
	}
	if isDiscoveryResponder(nil) {
		t.Fatal("nil discovery source was accepted")
	}
}


func TestReadDNSNameRejectsForwardCompressionPointer(t *testing.T) {
	msg := []byte{0xc0, 0x02, 0x00, 0x00, 0x00}
	if _, _, ok := readDNSName(msg, 0); ok {
		t.Fatal("forward DNS compression pointer should be rejected")
	}
}


func TestReadDNSNameAcceptsBackwardCompressionPointer(t *testing.T) {
	msg := []byte{3, 'f', 'o', 'o', 0, 0xc0, 0x00}
	name, next, ok := readDNSName(msg, 5)
	if !ok || name != "foo." || next != 7 {
		t.Fatalf("valid backward pointer decoded as %q at %d (ok=%v)", name, next, ok)
	}
}
