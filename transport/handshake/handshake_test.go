package handshake

import (
	"testing"
	"time"

	"github.com/rajatnai49/mini-quic/link"
)

func TestNormalHandshake(t *testing.T) {
	server_link, err := link.ListenUDP("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer server_link.Close()

	client_link, err := link.DialUDP(server_link.LocalAddr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer client_link.Close()

	server_result := make(chan HandshakeResponse, 1)
	go func() {
		server_result <- ServerHandshake(server_link)
	}()

	client_result := make(chan HandshakeResponse, 1)
	go func() {
		client_result <- ClientHandshake(client_link)
	}()

	select {
	case res := <-client_result:
		if res.Err != nil {
			t.Fatalf("client handshake failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("client handshake timeout error")
	}

	select {
	case res := <-server_result:
		if res.Err != nil {
			t.Fatalf("sever handshake failed: %v", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("server handshake timeout error")
	}
}

func TestClientHandshakeNoResponse(t *testing.T) {
	server_link, err := link.ListenUDP("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer server_link.Close()

	client_link, err := link.DialUDP(server_link.LocalAddr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer client_link.Close()

	start := time.Now()
	client_result := make(chan HandshakeResponse, 1)
	go func() {
		client_result <- ClientHandshake(client_link)
	}()

	select {
	case res := <-client_result:
		if res.Err == nil {
			t.Fatal("expected handshake to fail, but it succeeded")
		}
		t.Logf("handshake failed as expected with: %v", err)
	case <-time.After(7 * time.Second):
		t.Fatal("client handshake timeout error")
	}

	elapsed := time.Since(start)
	t.Logf("handshake failed after: %v", elapsed)
}
