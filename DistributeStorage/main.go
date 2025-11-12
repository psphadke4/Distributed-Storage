package main

import (
	"distributed/p2p"
	"log"
)

func main() {
	tcpOpts := p2p.TCPTransportOpts{
		ListenAddress: ":3004",
		HandshakeFunc: p2p.NOPhandshakeFunc,
		Decoder:       p2p.DefaultDecoder{},
	}
	t := p2p.NewTCPTransport(tcpOpts)
	if err := t.ListenAndAccept(); err != nil {
		log.Fatal(err)
	}

	select {}
}
