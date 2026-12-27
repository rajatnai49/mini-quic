package handshake

import "time"

type HandshakeResponse struct {
	Result HandshakeResult
	Err    error
}

type HandshakeResult struct {
	LocalSeq uint32
	PeerSeq  uint32
}

type State uint8

const (
	StateClosed State = iota
	StateListen
	StateSynSent
	StateSynReceived
	StateSynEstablished
)

const (
	attempt_timeout   = 500 * time.Millisecond
	max_attempt       = 10
	half_open_timeout = 30 * time.Second
)
