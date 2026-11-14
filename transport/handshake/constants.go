package transport

import "time"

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
