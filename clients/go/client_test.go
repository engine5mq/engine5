package engine5client

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/shamaton/msgpack"
)

// broker accepts connections and hands every received payload to the test.
type broker struct {
	t        *testing.T
	listener net.Listener
	reject   bool
	received chan Payload
	mu       sync.Mutex
	conns    []net.Conn
}

func startBroker(t *testing.T, reject bool) *broker {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	b := &broker{t: t, listener: listener, reject: reject, received: make(chan Payload, 100)}
	t.Cleanup(func() { listener.Close(); b.dropAll() })
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			b.mu.Lock()
			b.conns = append(b.conns, conn)
			b.mu.Unlock()
			go b.serve(conn)
		}
	}()
	return b
}

func (b *broker) serve(conn net.Conn) {
	for {
		var length uint32
		if binary.Read(conn, binary.BigEndian, &length) != nil {
			return
		}
		data := make([]byte, length)
		if _, err := io.ReadFull(conn, data); err != nil {
			return
		}
		var payload Payload
		if err := msgpack.Unmarshal(data, &payload); err != nil {
			b.t.Error(err)
			return
		}
		if payload.Command == CtConnect {
			if b.reject {
				b.send(conn, Payload{Command: CtConnectError, Content: "invalid auth key"})
			} else {
				b.send(conn, Payload{Command: CtConnectSuccess, InstanceId: payload.InstanceId})
			}
		}
		b.received <- payload
	}
}

func (b *broker) send(conn net.Conn, payload Payload) {
	data, _ := msgpack.Marshal(payload)
	_ = binary.Write(conn, binary.BigEndian, uint32(len(data)))
	_, _ = conn.Write(data)
}

func (b *broker) dropAll() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, conn := range b.conns {
		conn.Close()
	}
	b.conns = nil
}

func (b *broker) last() net.Conn {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.conns[len(b.conns)-1]
}

func (b *broker) expect(command string) Payload {
	b.t.Helper()
	timeout := time.After(3 * time.Second)
	for {
		select {
		case payload := <-b.received:
			if payload.Command == command {
				return payload
			}
		case <-timeout:
			b.t.Fatalf("no %s received", command)
		}
	}
}

func (b *broker) client() *Client {
	return NewClient(Options{
		Host: "127.0.0.1", Port: b.listener.Addr().(*net.TCPAddr).Port,
		InstanceID: "test", ConnectTimeout: 2 * time.Second, ReconnectInterval: 20 * time.Millisecond,
	})
}

func TestKeepConnectedListensAgainAfterTheConnectionEnds(t *testing.T) {
	b := startBroker(t, false)
	client := b.client()
	client.Handle("restart", func(any) any { return "ok" })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { client.KeepConnected(ctx, nil); close(done) }()

	for range 3 {
		if got := b.expect(CtListen).Subject; got != "restart" {
			t.Fatalf("listened to %q", got)
		}
		b.send(b.last(), Payload{Command: CtRequest, Subject: "restart", MessageId: "1", Content: "{}"})
		if got := b.expect(CtResponse); got.Content != `"ok"` || got.ResponseOfMessageId != "1" {
			t.Fatalf("unexpected response %+v", got)
		}
		b.dropAll()
	}
	cancel()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("KeepConnected did not end")
	}
	if client.IsConnected() {
		t.Fatal("still connected")
	}
}

func TestConnectReportsRejectionToEveryCaller(t *testing.T) {
	client := startBroker(t, true).client()
	var wg sync.WaitGroup
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := client.Connect(context.Background()); err == nil || errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("unexpected error: %v", err)
			}
		}()
	}
	wg.Wait()
}

func TestConnectFailsWithoutServer(t *testing.T) {
	b := startBroker(t, false)
	client := b.client()
	b.listener.Close()
	if client.Connect(context.Background()) == nil || client.IsConnected() {
		t.Fatal("expected an error")
	}
}

func TestRequestReturnsTheErrorOfTheOtherClient(t *testing.T) {
	b := startBroker(t, false)
	client := b.client()
	defer client.Close()
	go func() {
		request := b.expect(CtRequest)
		b.send(b.last(), Payload{Command: CtResponse, ResponseOfMessageId: request.MessageId, IsError: true, Content: `"no"`})
	}()
	if _, err := client.Request(context.Background(), "x", nil); err == nil || err.Error() != `"no"` {
		t.Fatalf("unexpected error: %v", err)
	}
}
