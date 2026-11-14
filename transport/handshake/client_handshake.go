package transport

import (
	"errors"
	"math/rand/v2"
	"miniquic/link"
	"miniquic/proto"
	"time"
)

func client_handshake(l link.Link) error {
	current_state := StateClosed
	client_isn := rand.Uint32N(10000)
	var recv_server_isn uint32

	for range max_attempt {
		if err := l.Send(&proto.Packet{Flags: proto.FlagSYN, Seq: client_isn}); err != nil {
			return err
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
				return err
			}
			if p.Flags == proto.FlagACK|proto.FlagSYN && p.Ack == client_isn+1 {
				recv_server_isn = p.Seq
				current_state = StateSynEstablished
				break
			}
		}

		if current_state == StateSynEstablished {
			if err := l.Send(&proto.Packet{Flags: proto.FlagACK, Seq: client_isn + 1, Ack: uint32(recv_server_isn) + 1}); err != nil {
				return err
			}
			return nil
		}
	}

	return errors.New("client handshake error after max attempts")
}
