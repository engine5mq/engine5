package server

import (
	"encoding/binary"
	"errors"
	"io"
	"net"
	"os"
	"runtime"
	"strings"
	"sync"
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
		authConfig:                    auth,
		exhaust:                       &Exhaust{queue: make(chan ExhaustEvent, 100)},
		waiting:                       make(chan Message),
		requestGate:                   make(chan *RequestGateObject, 100),
		ongoingRequests:               map[string]*OngoingRequest{},
		instanceGroupSelectionIndexes: map[string]*InstanceGroupIndexSelection{},
	}
	go op.LoopMessages()
	go op.LoopRequests()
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

func sendForTest(t *testing.T, conn net.Conn, payload Payload) {
	t.Helper()
	data, err := payload.toMsgPak()
	if err != nil {
		t.Error(err)
		return
	}
	if _, err := conn.Write(data); err != nil {
		t.Error(err)
	}
}

func receiveForTest(t *testing.T, conn net.Conn) Payload {
	t.Helper()
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	header := make([]byte, 4)
	if _, err := io.ReadFull(conn, header); err != nil {
		t.Error(err)
		return Payload{}
	}
	data := make([]byte, binary.BigEndian.Uint32(header))
	if _, err := io.ReadFull(conn, data); err != nil {
		t.Error(err)
		return Payload{}
	}
	payload, err := parsePayloadMsgPack(data)
	if err != nil {
		t.Error(err)
	}
	return payload
}

func connectForTest(t *testing.T, addr, name, group string) (net.Conn, Payload) {
	t.Helper()
	conn := dialForTest(t, addr)
	sendForTest(t, conn, Payload{Command: CtConnect, InstanceId: name, InstanceGroup: group})
	return conn, receiveForTest(t, conn)
}

func TestDuplicateInstanceKeepsReceivingAfterFirstCloses(t *testing.T) {
	addr := serveForTest(t, 10, &AuthConfig{})
	first, reply := connectForTest(t, addr, "orders-1", "orders")
	if reply.InstanceId != "orders-1" {
		t.Fatalf("first client was renamed: %+v", reply)
	}
	second, reply := connectForTest(t, addr, "orders-1", "orders")
	if reply.Command != CtConnectSuccess || !strings.HasPrefix(reply.InstanceId, "orders-1-") {
		t.Fatalf("duplicate was not renamed: %+v", reply)
	}
	sendForTest(t, second, Payload{Command: CtListen, Subject: "s"})
	receiveForTest(t, second)

	// Sunucu, client listeden çıktıktan sonra soketi kapatır.
	sendForTest(t, first, Payload{Command: CtClose})
	if !closedByServer(t, first, 2*time.Second) {
		t.Fatal("first client was not closed")
	}

	sender, _ := connectForTest(t, addr, "sender", "")
	sendForTest(t, sender, Payload{Command: CtEvent, Subject: "s", MessageId: "m"})
	if got := receiveForTest(t, second); got.Command != CtEvent || got.MessageId != "m" {
		t.Fatalf("remaining client did not get the event: %+v", got)
	}

	// Boşalan ad yeniden kullanılabilir.
	if _, reply := connectForTest(t, addr, "orders-1", "orders"); reply.InstanceId != "orders-1" {
		t.Fatalf("released name was not reusable: %+v", reply)
	}
}

func TestConcurrentConnectsGetUniqueNames(t *testing.T) {
	const count = 30
	addr := serveForTest(t, count, &AuthConfig{})
	names := make(chan string, count)
	var wg sync.WaitGroup
	for i := 0; i < count; i++ {
		conn := dialForTest(t, addr)
		wg.Add(1)
		go func() {
			defer wg.Done()
			sendForTest(t, conn, Payload{Command: CtConnect, InstanceId: "same"})
			names <- receiveForTest(t, conn).InstanceId
			sendForTest(t, conn, Payload{Command: CtListen, Subject: "s"})
			sendForTest(t, conn, Payload{Command: CtEvent, Subject: "s", MessageId: "m"})
			receiveForTest(t, conn)
		}()
	}
	wg.Wait()
	close(names)
	seen := map[string]bool{}
	for name := range names {
		if name == "" || seen[name] {
			t.Fatalf("empty or repeated name %q", name)
		}
		seen[name] = true
	}
	if len(seen) != count || !seen["same"] {
		t.Fatalf("unexpected names: %v", seen)
	}
}

func TestRepeatedConnectKeepsIdentity(t *testing.T) {
	addr := serveForTest(t, 1, &AuthConfig{})
	conn, _ := connectForTest(t, addr, "first", "g")
	sendForTest(t, conn, Payload{Command: CtConnect, InstanceId: "other", InstanceGroup: "x"})
	if got := receiveForTest(t, conn); got.InstanceId != "first" || got.InstanceGroup != "g" {
		t.Fatalf("identity changed: %+v", got)
	}
}

func TestClosedConnectionsLeaveNoGoroutines(t *testing.T) {
	addr := serveForTest(t, 20, &AuthConfig{})
	before := runtime.NumGoroutine()
	for i := 0; i < 20; i++ {
		conn, _ := connectForTest(t, addr, "c", "")
		conn.Close()
	}
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before {
		if time.Now().After(deadline) {
			t.Fatalf("goroutines leaked: %d before, %d after", before, runtime.NumGoroutine())
		}
		time.Sleep(5 * time.Millisecond)
	}
}
