package p2p

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTCPTransport(t *testing.T) {
	tcpopts := TCPTransportOpts{
		ListenAddress: ":3003",
		HandshakeFunc: NOPhandshakeFunc,
		Decoder:       DefaultDecoder{},
	}
	transport := NewTCPTransport(tcpopts)
	assert.Equal(t, ":3003", tcpopts.ListenAddress)
	assert.Nil(t, transport.ListenAndAccept())

}

func TestConsume(t *testing.T) {
	tcpopts := TCPTransportOpts{
		ListenAddress: ":3005",
		HandshakeFunc: NOPhandshakeFunc,
		Decoder:       DefaultDecoder{},
	}
	transport := NewTCPTransport(tcpopts)

	channe := transport.Consume()

	expected := RPC{
		Payload: []byte("prasad"),
	}
	select {
	case msg := <-channe:
		if string(msg.Payload) != "Prasad" {
			fmt.Printf("error: expected %v, got %v", expected.Payload, msg.Payload)
		}
	case <-time.After(time.Second):
		t.Error("timeout waiting for message")

	}

}
