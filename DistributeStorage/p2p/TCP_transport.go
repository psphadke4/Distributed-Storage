package p2p

import (
	"errors"
	"fmt"
	"net"
	"sync"
)

type TCPPeer struct {
	conn     net.Conn
	outbound bool
}
type TCPTransportOpts struct {
	ListenAddress string
	HandshakeFunc handshakeFunc
	Decoder       Decoder
}
type TCPTransport struct {
	TCPTransportOpts
	listener net.Listener
	mu       sync.RWMutex
	rpcchan  chan RPC
	peers    map[net.Addr]Peer
}

func NewTCPPeer(conn net.Conn, outbound bool) *TCPPeer {
	return &TCPPeer{
		conn:     conn,
		outbound: outbound,
	}
}

func NewTCPTransport(opts TCPTransportOpts) *TCPTransport {
	return &TCPTransport{
		TCPTransportOpts: opts,
		rpcchan:          make(chan RPC, 1024),
	}
}

func (t *TCPTransport) ListenAndAccept() error {
	var err error
	t.listener, err = net.Listen("tcp", t.ListenAddress)
	if err != nil {
		fmt.Println("Error starting TCP listener:", err)
		return err
	}
	go t.accept()
	return nil

}

func (t *TCPTransport) accept() {
	for {
		conn, err := t.listener.Accept()
		if errors.Is(err, net.ErrClosed) {
			return
		}
		go t.handleConn(conn)
		fmt.Printf("New connection : %+v\n", conn)
	}
}

func (t *TCPTransport) Consume() <-chan RPC {
	fmt.Println("message have been put into this channel")
	return t.rpcchan

}

func (t *TCPTransport) handleConn(conn net.Conn) {
	peer := NewTCPPeer(conn, true)

	if err := t.HandshakeFunc(peer); err != nil {
		fmt.Println("TCP handshake error", err)
		conn.Close()
	}
	msg := &RPC{}

	for {

		if err := t.Decoder.Decode(conn, msg); err != nil {
			fmt.Println("Erro in conneciton")
			continue
		}
		msg.From = conn.RemoteAddr()
		fmt.Printf("From %v : %v", msg.From, string(msg.Payload))
	}

}
