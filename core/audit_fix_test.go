package openp2p

import (
	"encoding/json"
	"sync"
	"testing"
	"time"
)

func TestAuditP2PAppTunnelBoundsAndIsActive(t *testing.T) {
	app := &p2pApp{}
	app.Init(1)
	if app.tunnelNum != 2 {
		t.Fatalf("Init(1) tunnelNum=%d, want 2", app.tunnelNum)
	}
	if app.Tunnel(-1) != nil || app.Tunnel(2) != nil {
		t.Fatalf("out of range tunnel index should return nil")
	}
	// relayIdxStart is 1 for tunnelNum=2; IsActive must not panic on hbTime[2].
	if app.IsActive() {
		t.Fatalf("app without relay tunnel should not be active")
	}
	app.whbTime[1] = time.Now()
	app.hbTime[1] = time.Now()
	if app.IsActive() {
		t.Fatalf("app without tunnel object should not be active")
	}
}

func TestAuditDecryptAndPaddingValidation(t *testing.T) {
	key := []byte("0123456789ABCDEF")
	out := make([]byte, 64)
	in := make([]byte, 64)
	cases := []int{-1, 0, 65, 15, 17}
	for _, n := range cases {
		if _, err := decryptBytes(key, out, in, n); err == nil {
			t.Fatalf("decryptBytes(len=%d) expected error", n)
		}
	}
	if _, err := encryptBytes(key, out, in, -1); err == nil {
		t.Fatalf("encryptBytes(-1) expected error")
	}
	if _, err := encryptBytes(key, out[:8], in, 8); err == nil {
		t.Fatalf("encryptBytes(small out) expected error")
	}
	if _, err := pkcs7UnPadding([]byte{1, 2, 3}, 0); err == nil {
		t.Fatalf("pkcs7UnPadding(dataLen=0) expected error")
	}
	if _, err := pkcs7UnPadding([]byte{1, 2, 3, 0x05}, 4); err == nil {
		t.Fatalf("pkcs7UnPadding(invalid pad len) expected error")
	}
	if _, err := pkcs7UnPadding([]byte{1, 1, 1, 2}, 4); err == nil {
		t.Fatalf("pkcs7UnPadding(inconsistent padding) expected error")
	}
}

func TestAuditParseHeaderBounds(t *testing.T) {
	var h PacketHeader
	if err := parseHeader(make([]byte, 19), &h); err == nil {
		t.Fatalf("parseHeader should reject <20 byte packet")
	}
	ipv6 := make([]byte, 24)
	ipv6[0] = 0x60
	if err := parseHeader(ipv6, &h); err == nil {
		t.Fatalf("parseHeader should reject IPv6 packet shorter than 40 bytes")
	}
	udp := make([]byte, 20)
	udp[0] = 0x45
	udp[9] = 17
	if err := parseHeader(udp, &h); err == nil {
		t.Fatalf("parseHeader should reject UDP packet shorter than 24 bytes")
	}
	validUDP := make([]byte, 24)
	validUDP[0] = 0x45
	validUDP[9] = 17
	validUDP[16], validUDP[17], validUDP[18], validUDP[19] = 10, 2, 3, 4
	validUDP[22], validUDP[23] = 0x1f, 0x90
	if err := parseHeader(validUDP, &h); err != nil {
		t.Fatalf("parseHeader valid UDP error: %v", err)
	}
	if h.dst != 0x0a020304 || h.port != 8080 {
		t.Fatalf("parseHeader parsed dst=%x port=%d", h.dst, h.port)
	}
}

func mustSDWANJSON(t *testing.T, info SDWANInfo) string {
	t.Helper()
	b, err := json.Marshal(info)
	if err != nil {
		t.Fatalf("marshal SDWANInfo: %v", err)
	}
	return string(b)
}

func TestAuditCompareSDWANConfigDetectsChanges(t *testing.T) {
	base := SDWANInfo{
		ID: 1, Name: "network1", Gateway: "10.2.3.254/24", Mode: "central",
		CentralNode: "wxex_123", TunnelNum: 4, Mtu: 1420,
		Nodes: []*SDWANNode{
			{Name: "a", IP: "10.2.3.1", Resource: "192.168.1.0/24"},
			{Name: "b", IP: "10.2.3.2", Resource: "192.168.2.0/24"},
		},
	}
	sameOrderShifted := base
	sameOrderShifted.Nodes = []*SDWANNode{base.Nodes[1], base.Nodes[0]}
	if !compareSDWANConfig(mustSDWANJSON(t, base), mustSDWANJSON(t, sameOrderShifted)) {
		t.Fatalf("same config with reordered nodes should compare equal")
	}
	changedGateway := base
	changedGateway.Gateway = "10.2.4.254/24"
	if compareSDWANConfig(mustSDWANJSON(t, base), mustSDWANJSON(t, changedGateway)) {
		t.Fatalf("gateway change should be detected")
	}
	changedResource := base
	changedResource.Nodes = []*SDWANNode{
		{Name: "a", IP: "10.2.3.1", Resource: "192.168.9.0/24"},
		{Name: "b", IP: "10.2.3.2", Resource: "192.168.2.0/24"},
	}
	if compareSDWANConfig(mustSDWANJSON(t, base), mustSDWANJSON(t, changedResource)) {
		t.Fatalf("node resource change should be detected")
	}
	changedMtu := base
	changedMtu.Mtu = 1400
	if compareSDWANConfig(mustSDWANJSON(t, base), mustSDWANJSON(t, changedMtu)) {
		t.Fatalf("mtu change should be detected")
	}
	if compareSDWANConfig("", mustSDWANJSON(t, base)) {
		t.Fatalf("empty config should not compare equal")
	}
}

func TestAuditIPTreeConcurrentAccess(t *testing.T) {
	tree := NewIPTree("")
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func(seed int) {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				ip := uint32(0x0a000000 + seed*1000 + i)
				tree.AddIntIP(ip, ip+1, nil)
				_ = tree.Contains("10.0.0.1")
				_ = tree.Size()
				if i%3 == 0 {
					tree.DelIntIP(ip, ip+1)
				}
			}
		}(g)
	}
	wg.Wait()
	tree.Print()
	_ = tree.Size()
}