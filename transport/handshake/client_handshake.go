package handshake

import (
	"errors"
	"math/rand/v2"
	"time"

	"github.com/rajatnai49/mini-quic/link"
	"github.com/rajatnai49/mini-quic/proto"
)

func ClientHandshake(l link.Link) HandshakeResponse {
	current_state := StateClosed
	client_isn := rand.Uint32N(10000)
	var recv_server_isn uint32

	for range max_attempt {
		if err := l.Send(&proto.Packet{Flags: proto.FlagSYN, Seq: client_isn}); err != nil {
			return HandshakeResponse{Err: err}
		}
		current_state = StateSynSent
		dead_line := time.Now().Add(attempt_timeout)
		for {
			remaining := time.Until(dead_line)
			if remaining <= 0 {
				break
			}

			p, _, err := l.Recv(remaining)
			if err == link.ErrTimeout {
				break
			}
			if err != nil {
				return HandshakeResponse{Err: err}
			}
			if p.Flags == proto.FlagACK|proto.FlagSYN && p.Ack == client_isn+1 {
				recv_server_isn = p.Seq
				current_state = StateSynEstablished
				break
			}
		}

		if current_state == StateSynEstablished {
			if err := l.Send(&proto.Packet{Flags: proto.FlagACK, Seq: client_isn + 1, Ack: recv_server_isn + 1}); err != nil {
				return HandshakeResponse{Err: err}
			}
			return HandshakeResponse{
				Result: HandshakeResult{
					LocalSeq: client_isn + 1,
					PeerSeq:  recv_server_isn + 1,
				},
			}
		}
	}

	return HandshakeResponse{Err: errors.New("client handshake error after max attempts")}
}
