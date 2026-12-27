package server

import (
	"errors"
	"io"
	"net"
	"os"
	"testing"
	"time"
)

func serveForTest(t *testing.T, maxConnections int, auth *AuthConfig) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	op := &MessageOperator{
		clientConnectionQueue: NewTaskQueue(1),
		authConfig:            auth,
		exhaust:               &Exhaust{queue: make(chan ExhaustEvent, 100)},
	}
	go serve(ln, op, maxConnections, time.Minute)
	return ln.Addr().String()
}

func dialForTest(t *testing.T, addr string) net.Conn {
	t.Helper()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

// closedByServer reports whether the server closes conn within the wait.
func closedByServer(t *testing.T, conn net.Conn, wait time.Duration) bool {
	t.Helper()
	conn.SetReadDeadline(time.Now().Add(wait))
	_, err := conn.Read(make([]byte, 1))
	if err == nil {
		t.Fatal("unexpected data from server")
	}
	return !errors.Is(err, os.ErrDeadlineExceeded)
}

func TestServeLimitsConnectionsAndFreesSlots(t *testing.T) {
	addr := serveForTest(t, 2, &AuthConfig{})
	first, second := dialForTest(t, addr), dialForTest(t, addr)
	if !closedByServer(t, dialForTest(t, addr), 2*time.Second) {
		t.Fatal("connection over the limit was accepted")
	}
	if closedByServer(t, second, 50*time.Millisecond) {
		t.Fatal("connection within the limit was closed")
	}

	// CONNECT göndermeden kopan bağlantı da yerini boşaltmalı.
	first.Close()
	deadline := time.Now().Add(2 * time.Second)
	for closedByServer(t, dialForTest(t, addr), 50*time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("slot was not freed after disconnect")
		}
	}
}

func TestServeClosesConnectionAfterFailedAuth(t *testing.T) {
	addr := serveForTest(t, 1, &AuthConfig{AuthSecret: []byte("secret"), RequireAuth: true})
	conn := dialForTest(t, addr)
	data, err := (&Payload{Command: CtConnect, InstanceId: "x", AuthKey: "wrong"}).toMsgPak()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Write(data); err != nil {
		t.Fatal(err)
	}
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, err := io.Copy(io.Discard, conn); err != nil {
		t.Fatalf("connection was not closed: %v", err)
	}
}

func TestTaskQueueRunsInOrder(t *testing.T) {
	tq := NewTaskQueue(1)
	results := make(chan int, 500)
	for i := 0; i < cap(results); i++ {
		tq.Enqueue(func() { results <- i })
	}
	for want := 0; want < cap(results); want++ {
		if got := <-results; got != want {
			t.Fatalf("task %d ran in position %d", got, want)
		}
	}
}
