package discovery

import (
	"encoding/binary"
	"net"
	"strings"
	"testing"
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
