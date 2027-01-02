package server

import (
	"encoding/binary"
	"io"
	"net"
	"testing"
	"time"
)

const testIdleTimeout = 400 * time.Millisecond

type testPeer struct {
	conn     net.Conn
	received chan Payload // bağlantı kapanınca kapanır
}

func connectPeer(t *testing.T, address, name string) *testPeer {
	t.Helper()
	conn, err := net.Dial("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	peer := &testPeer{conn: conn, received: make(chan Payload, 100)}
	go func() {
		defer close(peer.received)
		for {
			var length uint32
			if binary.Read(conn, binary.BigEndian, &length) != nil {
				return
			}
			data := make([]byte, length)
			if _, err := io.ReadFull(conn, data); err != nil {
				return
			}
			payload, _ := parsePayloadMsgPack(data)
			peer.received <- payload
		}
	}()
	peer.send(t, Payload{Command: CtConnect, InstanceId: name, AuthKey: "secret"})
	peer.expect(t, CtConnectSuccess)
	return peer
}

func (p *testPeer) send(t *testing.T, payload Payload) {
	t.Helper()
	data, err := payload.toMsgPak()
	if err == nil {
		_, err = p.conn.Write(data)
	}
	if err != nil {
		t.Fatal(err)
	}
}

func (p *testPeer) expect(t *testing.T, command string) {
	t.Helper()
	select {
	case payload, open := <-p.received:
		if !open || payload.Command != command {
			t.Fatalf("expected %s, got %q (open: %v)", command, payload.Command, open)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("no %s", command)
	}
}

func TestConnectionTimeoutStartsAgainWithEveryMessage(t *testing.T) {
	op := &MessageOperator{
		waiting: make(chan Message), clientConnectionQueue: NewTaskQueue(1),
		haveNewRequests: make(chan struct{}, 1), exhaust: &Exhaust{queue: make(chan ExhaustEvent, 1000)},
		authConfig: &AuthConfig{AuthSecret: []byte("secret"), RequireAuth: true, AllowedClients: map[string]ClientPermissions{
			"default": {CanPublish: true, CanSubscribe: true, AllowedSubjects: []string{"*"}, RateLimit: 60}}},
	}
	go op.LoopMessages()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			conn.SetDeadline(time.Now().Add(testIdleTimeout))
			handleConnection(conn, op, testIdleTimeout)
		}
	}()

	address := listener.Addr().String()
	sender := connectPeer(t, address, "sender")
	receiver := connectPeer(t, address, "receiver")
	receiver.send(t, Payload{Command: CtListen, Subject: "orders"})
	receiver.expect(t, CtRecieved)
	idle := connectPeer(t, address, "idle")

	// Toplam süre, zaman aşımının üç katı.
	for range 12 {
		time.Sleep(testIdleTimeout / 4)
		sender.send(t, Payload{Command: CtEvent, Subject: "orders", MessageId: "1", Content: "{}"})
		sender.expect(t, CtRecieved)
		receiver.expect(t, CtEvent)
	}
	select {
	case _, open := <-idle.received:
		if open {
			t.Fatal("idle client received a message")
		}
	default:
		t.Fatal("idle connection is still open")
	}

	// Kullanım bitince onlar da kapanır.
	select {
	case _, open := <-sender.received:
		if open {
			t.Fatal("unexpected message")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the unused connection was not closed")
	}
}
