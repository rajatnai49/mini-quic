package transport

import (
	"errors"
	"io"
	"time"

	"github.com/rajatnai49/mini-quic/link"
	"github.com/rajatnai49/mini-quic/proto"
	"github.com/rajatnai49/mini-quic/transport/handshake"
)

const (
	timeout           = 500 * time.Millisecond
	maxTries          = 10
	maxInvalidPackets = 10
)

func Send(l link.Link, r io.Reader) error {
	handshake_res := handshake.ClientHandshake(l)

	if handshake_res.Err != nil {
		panic(handshake_res.Err)
	}

	buf := make([]byte, proto.MaxPayload)
	seq := handshake_res.Result.LocalSeq

	for {
		n, readErr := io.ReadFull(r, buf)
		if readErr != nil &&
			readErr != io.EOF &&
			readErr != io.ErrUnexpectedEOF {
			return readErr
		}

		if n > 0 {
			pkt := &proto.Packet{
				Seq:     seq,
				Flags:   proto.FlagDATA,
				Payload: append([]byte(nil), buf[:n]...),
			}

			acked := false

			for range maxTries {
				if err := l.Send(pkt); err != nil {
					return err
				}
				for {
					ack, _, err := l.Recv(timeout)
					if err == link.ErrTimeout {
						break
					}
					if err != nil {
						return err
					}

					if ack.Flags.Has(proto.FlagACK) &&
						ack.Ack == seq+1 {
						acked = true
						break
					}
				}

				if acked {
					break
				}
			}
			if !acked {
				return errors.New("data transfer failed")
			}

			seq++
		}

		if readErr == io.EOF ||
			readErr == io.ErrUnexpectedEOF {
			break
		}
	}

	fin := &proto.Packet{
		Seq:   seq,
		Flags: proto.FlagFIN,
	}

	for range maxTries {
		if err := l.Send(fin); err != nil {
			return err
		}

		p, _, err := l.Recv(timeout)
		if err == link.ErrTimeout {
			continue
		}
		if err != nil {
			return err
		}

		if p.Flags.Has(proto.FlagFIN) &&
			p.Flags.Has(proto.FlagACK) {
			return nil
		}
	}

	return errors.New("connection close failed")
}

func Receive(l link.Link, w io.Writer) error {
	handshake_res := handshake.ServerHandshake(l)

	if handshake_res.Err != nil {
		panic(handshake_res.Err)
	}

	expected := handshake_res.Result.PeerSeq

	for {
		p, _, err := l.Recv(30 * time.Second)
		if err != nil {
			return err
		}

		switch {
		case p.Flags.Has(proto.FlagDATA):
			if p.Seq == expected {
				if _, err := w.Write(p.Payload); err != nil {
					return err
				}
				expected++
			}

			if err := l.Send(&proto.Packet{
				Flags: proto.FlagACK,
				Ack:   expected,
			}); err != nil {
				return err
			}

		case p.Flags.Has(proto.FlagFIN):
			if p.Seq != expected {
				continue
			}

			return l.Send(&proto.Packet{
				Seq:   p.Seq,
				Ack:   expected + 1,
				Flags: proto.FlagFIN | proto.FlagACK,
			})
		}
	}
}
