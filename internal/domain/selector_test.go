package domain

import (
	"net"
	"testing"
)

func TestRoundRobinSelectorCyclesInOrder(t *testing.T) {
	var s RoundRobinSelector
	mac := func(b byte) net.HardwareAddr {
		return net.HardwareAddr{0, 0, 0, 0, 0, b}
	}
	f := []Forwarder{
		{ID: 1, MAC: mac(1)},
		{ID: 2, MAC: mac(2)},
		{ID: 3, MAC: mac(3)},
	}
	var order []byte
	for i := 0; i < 6; i++ {
		p := s.Select(f)
		if p == nil {
			t.Fatal("unexpected nil")
		}
		order = append(order, p.MAC[5])
	}
	want := []byte{1, 2, 3, 1, 2, 3}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("at %d: got %v want %v", i, order, want)
		}
	}
}
