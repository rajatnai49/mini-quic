package handshake

import (
	"math/rand/v2"
	"time"

	"github.com/rajatnai49/mini-quic/helpers"
	"github.com/rajatnai49/mini-quic/link"
	"github.com/rajatnai49/mini-quic/proto"
)

func ServerHandshake(l link.Link) HandshakeResponse {
	current_state := StateListen
	var recv_client_isn uint32
	var server_isn uint32

	for {
		p, addr, err := l.Recv(30 * time.Second)

		if err == link.ErrTimeout {
			continue
		}
		if err != nil {
			return HandshakeResponse{Err: err}
		}

		if p.Flags == proto.FlagSYN {
			if err := l.SetPeer(addr); err != nil {
				return HandshakeResponse{Err: err}
			}

			server_isn = rand.Uint32N(10000)
			recv_client_isn = p.Seq
			if err := l.Send(&proto.Packet{Flags: proto.FlagSYN | proto.FlagACK, Seq: server_isn, Ack: recv_client_isn + 1}); err != nil {
				return HandshakeResponse{Err: err}
			}
			current_state = StateSynReceived

			half_open_deadline := time.Now().Add(half_open_timeout)

			for {
				remaining := time.Until(half_open_deadline)
				if remaining <= 0 {
					break
				}

				p, ack_addr, err := l.Recv(remaining)
				if err == link.ErrTimeout {
					break
				}
				if err != nil {
					return HandshakeResponse{Err: err}
				}
				if !helpers.AddrEqual(addr, ack_addr) {
					continue
				}

				if p.Flags == proto.FlagSYN && p.Seq == recv_client_isn {
					if err := l.Send(&proto.Packet{Flags: proto.FlagSYN | proto.FlagACK, Seq: server_isn, Ack: recv_client_isn + 1}); err != nil {
						return HandshakeResponse{Err: err}
					}
					continue
				} else if p.Flags == proto.FlagACK {
					if p.Ack == server_isn+1 && p.Seq == recv_client_isn+1 {
						current_state = StateSynEstablished
						break
					}
				} else {
					// anything else is ignored on purpose
				}
			}

			if current_state == StateSynEstablished {
				break
			}
			current_state = StateListen
		}
	}
	return HandshakeResponse{
		Result: HandshakeResult{
			LocalSeq: server_isn + 1,
			PeerSeq: recv_client_isn + 1,
		},
	}
}
