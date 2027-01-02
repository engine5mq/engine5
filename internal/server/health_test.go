package server

import (
	"net"
	"testing"
)

func TestCheckPort(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	if err := checkPort(port); err != nil {
		t.Fatalf("listening port reported unhealthy: %v", err)
	}
	ln.Close()
	if checkPort(port) == nil {
		t.Fatal("closed port reported healthy")
	}
}
