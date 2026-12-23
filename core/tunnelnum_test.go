package openp2p

import "testing"

func TestAppTunnelNumFollowsSDWANTunnelNum(t *testing.T) {
	old := gConf.getSDWAN()
	defer gConf.setSDWAN(old)
	gConf.setSDWAN(SDWANInfo{TunnelNum: 3})

	if got := appTunnelNum(AppConfig{SrcPort: 0}); got != 3 {
		t.Fatalf("memapp tunnelNum=%d, want 3", got)
	}
	if got := appTunnelNum(AppConfig{SrcPort: 8080}); got != 2 {
		t.Fatalf("normal app tunnelNum=%d, want 2", got)
	}

	gConf.setSDWAN(SDWANInfo{TunnelNum: 1})
	if got := appTunnelNum(AppConfig{SrcPort: 0}); got != 2 {
		t.Fatalf("memapp tunnelNum without server value=%d, want 2", got)
	}
}