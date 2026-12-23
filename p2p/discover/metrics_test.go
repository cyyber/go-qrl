// Copyright 2026 The go-ethereum Authors
// This file is part of the go-ethereum library.
//
// The go-ethereum library is free software: you can redistribute it and/or modify
// it under the terms of the GNU Lesser General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// The go-ethereum library is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Lesser General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with the go-ethereum library. If not, see <http://www.gnu.org/licenses/>.

package discover

import (
	"testing"

	"github.com/theQRL/go-qrl/metrics"
)

// This test pings a listener, as run by a devp2p bootnode, and checks that the
// packet is counted by its wire name, and not as a bad packet.
func TestMetricsListener(t *testing.T) {
	metrics.Enable()

	listener := startLocalhostV5(t, Config{})
	defer listener.Close()
	remote := startLocalhostV5(t, Config{})
	defer remote.Close()

	var (
		v5bad = v5BadPacketMeter.Snapshot().Count()
		pings = metrics.GetOrRegisterMeter(ingressMeterName+"/PING/v5", nil).Snapshot().Count()
	)
	if err := remote.Ping(listener.Self()); err != nil {
		t.Fatal(err)
	}
	if n := v5BadPacketMeter.Snapshot().Count() - v5bad; n != 0 {
		t.Errorf("v5 bad packet meter counted %d packets", n)
	}
	if n := metrics.GetOrRegisterMeter(ingressMeterName+"/PING/v5", nil).Snapshot().Count() - pings; n != 1 {
		t.Errorf("PING/v5 ingress meter counted %d, want 1", n)
	}
}
