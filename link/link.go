package link

import (
	"errors"
	"net"
	"time"

	"github.com/rajatnai49/mini-quic/proto"
)

var (
	ErrTimeout = errors.New("recv timeout")
	ErrClosed  = errors.New("link closed")
)

type Link interface {
	Send(p *proto.Packet) error
	Recv(timeout time.Duration) (*proto.Packet, net.Addr, error)
	SetPeer(addr net.Addr) error
	Close() error
}
