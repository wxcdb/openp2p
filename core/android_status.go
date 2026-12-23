package openp2p

import (
	"encoding/json"
)

// AndroidSDWANNodeStatus is the runtime tunnel status of one SD-WAN peer.
// It is serialized as JSON and consumed by the Android client.
type AndroidSDWANNodeStatus struct {
	PeerNode    string `json:"peerNode"`
	Present     bool   `json:"present"`
	Connected   bool   `json:"connected"`
	Direct      bool   `json:"direct"`
	Relay       bool   `json:"relay"`
	RelayNode   string `json:"relayNode,omitempty"`
	RelayMode   string `json:"relayMode,omitempty"`
	LinkMode    string `json:"linkMode,omitempty"`
	RttMs       int32  `json:"rttMs,omitempty"`
	ConnectTime int64  `json:"connectTime,omitempty"`
	Error       string `json:"error,omitempty"`
}

// AndroidSDWANStatus is the snapshot returned by GetAndroidSDWANStatus.
type AndroidSDWANStatus struct {
	Online      bool                              `json:"online"`
	Node        string                            `json:"node,omitempty"`
	Mode        string                            `json:"mode,omitempty"`
	CentralNode string                            `json:"centralNode,omitempty"`
	Nodes       map[string]AndroidSDWANNodeStatus `json:"nodes"`
}

// GetAndroidSDWANStatus returns a JSON snapshot of the current SD-WAN peer
// tunnels (connected/direct/relay, link mode, RTT, last error). It is called
// by the Android UI for the node list status display.
func GetAndroidSDWANStatus() string {
	status := AndroidSDWANStatus{
		Nodes: map[string]AndroidSDWANNodeStatus{},
	}
	if sw := gConf.getSDWAN(); sw.Mode != "" || sw.CentralNode != "" {
		status.Mode = sw.Mode
		status.CentralNode = sw.CentralNode
	}
	if GNetwork == nil {
		b, _ := json.Marshal(status)
		return string(b)
	}
	status.Online = GNetwork.online
	status.Node = gConf.Network.Node

	GNetwork.apps.Range(func(_, v interface{}) bool {
		app, ok := v.(*p2pApp)
		if !ok || app == nil || app.config.SrcPort != 0 {
			return true
		}
		peer := app.config.PeerNode
		if peer == "" || peer == status.Node {
			return true
		}
		st := AndroidSDWANNodeStatus{
			PeerNode: peer,
			Present:  true,
			Connected: app.IsActive(),
		}

		var activeTunnel *P2PTunnel
		tunnelIdx := -1
		if t := app.Tunnel(0); t != nil && t.isActive() {
			st.Direct = true
			activeTunnel = t
			tunnelIdx = 0
		}
		if !st.Direct {
			for i := app.relayIdxStart; i < app.tunnelNum; i++ {
				t := app.Tunnel(i)
				if t != nil && t.isActive() {
					st.Relay = true
					activeTunnel = t
					tunnelIdx = i
					if i < len(app.relayNode) {
						st.RelayNode = app.relayNode[i]
					}
					if st.RelayNode == "" {
						st.RelayNode = t.config.PeerNode
					}
					if i < len(app.relayMode) {
						st.RelayMode = app.relayMode[i]
					}
					if st.RelayMode == "" {
						st.RelayMode = t.config.relayMode
					}
					break
				}
			}
		}
		if activeTunnel != nil {
			st.LinkMode = activeTunnel.linkModeWeb
			if st.LinkMode == "" {
				st.LinkMode = activeTunnel.config.linkMode
			}
			if tunnelIdx >= 0 && tunnelIdx < len(app.rtt) {
				rtt := app.rtt[tunnelIdx].Load()
				if rtt > 0 && rtt != DefaultRtt {
					st.RttMs = rtt
				}
			}
		}
		if !st.Connected {
			st.Error = app.errMsg
			if st.Error == "" {
				st.Error = app.config.errMsg
			}
		}
		if ct := app.ConnectTime(); !ct.IsZero() {
			st.ConnectTime = ct.Unix()
		}

		if old, exists := status.Nodes[peer]; !exists || (!old.Connected && st.Connected) {
			status.Nodes[peer] = st
		}
		return true
	})

	b, _ := json.Marshal(status)
	return string(b)
}