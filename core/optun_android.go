// optun_android.go
//go:build android
// +build android

package openp2p

import (
	"errors"
	"time"
)

const (
	tunIfaceName    = "optun"
	PIHeaderSize    = 0
	ReadTunBuffSize = 2048
	ReadTunBuffNum  = 16
)

func (t *optun) Start(localAddr string, detail *SDWANInfo) error {
	t.stopCh = make(chan struct{})
	return nil
}

func (t *optun) Read(bufs [][]byte, sizes []int, offset int) (n int, err error) {
	select {
	case buf, ok := <-AndroidReadTun:
		if !ok {
			return 0, errors.New("android read tun stopped")
		}
		bufs[0] = buf
		sizes[0] = len(bufs[0])
		return 1, nil
	case <-t.stopCh:
		return 0, errors.New("android read tun stopped")
	}
}

func (t *optun) Write(bufs [][]byte, offset int) (int, error) {
	select {
	case AndroidWriteTun <- bufs[0]:
		return len(bufs[0]), nil
	case <-t.stopCh:
		return 0, errors.New("android write tun stopped")
	}
}

func AndroidRead(data []byte, n int) {
	if n <= 0 || n > len(data) {
		return
	}
	buf := make([]byte, n)
	copy(buf, data[:n])
	select {
	case AndroidReadTun <- buf:
	default:
		gLog.w("AndroidReadTun queue full, drop packet len=%d", n)
	}
}

func AndroidWrite(buf []byte, timeoutMs int) int {
	if len(buf) == 0 || timeoutMs <= 0 {
		return 0
	}
	timeout := time.Duration(timeoutMs) * time.Millisecond
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case p := <-AndroidWriteTun:
		if len(p) == 0 || len(p) > len(buf) {
			gLog.e("AndroidWrite drop packet len=%d, buffer=%d", len(p), len(buf))
			return 0
		}
		if mtu := int(gConf.getSDWAN().Mtu); mtu > 0 && len(p) > mtu {
			gLog.w("AndroidWrite packet too large %d > mtu %d", len(p), mtu)
		}
		n := copy(buf, p)
		return n
	case <-timer.C:
		return 0
	}
}

func GetAndroidSDWANConfig(buf []byte) int {
	if cached := androidTakeReplayConfig(); cached != "" {
		n := copy(buf, cached)
		gLog.i("AndroidSDWANConfig replay=%s", cached[:n])
		return n
	}
	select {
	case p := <-AndroidSDWANConfig:
		n := copy(buf, p)
		gLog.i("AndroidSDWANConfig=%s", p[:n])
		return n
	case <-time.After(500 * time.Millisecond):
		return 0
	}
}

func GetAndroidNodeName() string {
	gLog.i("GetAndroidNodeName=%s", gConf.Network.Node)
	return gConf.Network.Node
}

func setTunAddr(ifname, localAddr, remoteAddr string, wintun interface{}) error {
	// TODO:
	return nil
}

func addRoute(dst, gw, ifname string) error {
	// TODO:
	return nil
}

func delRoute(dst, gw string) error {
	// TODO:
	return nil
}

func delRoutesByGateway(gateway string) error {
	// TODO:
	return nil
}

