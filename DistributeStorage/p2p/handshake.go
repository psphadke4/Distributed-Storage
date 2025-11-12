package p2p

type handshakeFunc func(Peer) error

func NOPhandshakeFunc(Peer) error { return nil }
