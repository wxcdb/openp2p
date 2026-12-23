package openp2p

import (
	"sync"

	"github.com/openp2p-cn/wireguard-go/tun"
)

const optunMTU = 1420

var AndroidSDWANConfig chan []byte
var AndroidReadTun chan []byte
var AndroidWriteTun chan []byte
var preAndroidSDWANConfig string
var androidConfigMu sync.Mutex
var androidReplayConfig bool

func EnableAndroidSDWANReplay() {
	androidConfigMu.Lock()
	androidReplayConfig = preAndroidSDWANConfig != ""
	androidConfigMu.Unlock()
}

func androidSetPreConfig(s string) {
	androidConfigMu.Lock()
	preAndroidSDWANConfig = s
	androidConfigMu.Unlock()
}

func androidGetPreConfig() string {
	androidConfigMu.Lock()
	defer androidConfigMu.Unlock()
	return preAndroidSDWANConfig
}

func androidTakeReplayConfig() string {
	androidConfigMu.Lock()
	defer androidConfigMu.Unlock()
	if androidReplayConfig && preAndroidSDWANConfig != "" {
		androidReplayConfig = false
		return preAndroidSDWANConfig
	}
	return ""
}

type optun struct {
	tunName  string
	dev      tun.Device
	stopCh   chan struct{}
	stopOnce sync.Once
}

func (t *optun) Stop() error {
	t.stopOnce.Do(func() {
		if t.stopCh != nil {
			close(t.stopCh)
		}
		if t.dev != nil {
			t.dev.Close()
		}
	})
	return nil
}
func init() {
	AndroidSDWANConfig = make(chan []byte, 1)
	AndroidReadTun = make(chan []byte, 1000)
	AndroidWriteTun = make(chan []byte, 1000)
}
