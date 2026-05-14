package repo

import (
	"net"
	"testing"
	"time"

	"github.com/SepehrImanian/glbp/internal/domain"
)

func TestMemoryForwardersDistinctOwnersSameID(t *testing.T) {
	m := NewMemory()
	now := time.Now()
	hold := time.Minute

	a := net.ParseIP("10.0.0.1").To4()
	b := net.ParseIP("10.0.0.2").To4()
	macA := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x01}
	macB := net.HardwareAddr{0x00, 0x11, 0x22, 0x33, 0x44, 0x02}

	m.UpsertForwarder(domain.Forwarder{ID: 1, OwnerIP: a, MAC: macA, LastSeen: now})
	m.UpsertForwarder(domain.Forwarder{ID: 1, OwnerIP: b, MAC: macB, LastSeen: now})

	got := m.ListForwarders(now, hold)
	if len(got) != 2 {
		t.Fatalf("expected 2 forwarders, got %d", len(got))
	}
}

func TestMemoryForwardersUpsertSameOwnerReplaces(t *testing.T) {
	m := NewMemory()
	now := time.Now()
	hold := time.Minute
	owner := net.ParseIP("10.0.0.1").To4()
	mac1 := net.HardwareAddr{1, 1, 1, 1, 1, 1}
	mac2 := net.HardwareAddr{2, 2, 2, 2, 2, 2}

	m.UpsertForwarder(domain.Forwarder{ID: 1, OwnerIP: owner, MAC: mac1, LastSeen: now})
	m.UpsertForwarder(domain.Forwarder{ID: 1, OwnerIP: owner, MAC: mac2, LastSeen: now.Add(time.Second)})

	got := m.ListForwarders(now.Add(2*time.Second), hold)
	if len(got) != 1 {
		t.Fatalf("expected 1 forwarder after upsert, got %d", len(got))
	}
	if string(got[0].MAC) != string(mac2) {
		t.Fatalf("expected latest MAC, got %s", got[0].MAC)
	}
}
