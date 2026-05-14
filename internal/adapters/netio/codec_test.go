package netio

import (
	"net"
	"reflect"
	"testing"

	"github.com/SepehrImanian/glbp/internal/ports"
)

func TestHelloCodecRoundTrip(t *testing.T) {
	msg := ports.HelloMessage{
		GroupID:   10,
		VirtualIP: net.ParseIP("10.21.8.10").To4(),
		Priority:  150,
		Weight:    100,
		Role:      2,
		Forwarders: []ports.ForwarderTLV{
			{ID: 1, Weight: 100, MAC: [6]byte{0, 1, 2, 3, 4, 5}},
			{ID: 2, Weight: 50, MAC: [6]byte{6, 7, 8, 9, 10, 11}},
		},
	}
	b, err := encodeHello(msg)
	if err != nil {
		t.Fatal(err)
	}
	got, err := decodeHello(b)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, msg) {
		t.Fatalf("decode mismatch:\n got  %#v\n want %#v", got, msg)
	}
}
