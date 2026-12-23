package openp2p

import (
	"encoding/json"
	"testing"
)

func TestAndroidSDWANStatusSnapshot(t *testing.T) {
	oldG := GNetwork
	defer func() { GNetwork = oldG }()

	GNetwork = &P2PNetwork{}
	GNetwork.online = true

	app := &p2pApp{config: AppConfig{PeerNode: "peer-a", SrcPort: 0, errMsg: "peer offline"}}
	app.Init(2)
	GNetwork.apps.Store(uint64(1), app)

	var st AndroidSDWANStatus
	if err := json.Unmarshal([]byte(GetAndroidSDWANStatus()), &st); err != nil {
		t.Fatalf("unmarshal status: %v", err)
	}
	if !st.Online {
		t.Fatalf("expected online=true")
	}
	node, ok := st.Nodes["peer-a"]
	if !ok {
		t.Fatalf("expected node peer-a in %+v", st.Nodes)
	}
	if !node.Present || node.Connected || node.Error != "peer offline" {
		t.Fatalf("unexpected node status: %+v", node)
	}

	GNetwork = nil
	st = AndroidSDWANStatus{}
	if err := json.Unmarshal([]byte(GetAndroidSDWANStatus()), &st); err != nil {
		t.Fatalf("unmarshal nil-network status: %v", err)
	}
	if st.Online || len(st.Nodes) != 0 {
		t.Fatalf("unexpected nil-network status: %+v", st)
	}
}