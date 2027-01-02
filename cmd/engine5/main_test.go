package main

import (
	"net"
	"os"
	"os/exec"
	"strconv"
	"testing"
	"time"
)

// Test programı, ENGINE5_TEST_RUN verildiğinde broker'ın kendisidir.
func TestMain(m *testing.M) {
	if os.Getenv("ENGINE5_TEST_RUN") != "" {
		os.Args = os.Args[:1]
		main()
		return
	}
	os.Exit(m.Run())
}

func TestListensOnTheGivenHostAndEndsWithStdin(t *testing.T) {
	free, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := strconv.Itoa(free.Addr().(*net.TCPAddr).Port)
	free.Close()

	broker := exec.Command(os.Args[0])
	broker.Env = append(os.Environ(), "ENGINE5_TEST_RUN=1", "E5_PORT="+port, "LISTEN_HOST=127.0.0.1",
		"EXIT_WITH_STDIN=true", "ENABLE_TLS=false", "AUTH_SECRET=x")
	stdin, err := broker.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := broker.Start(); err != nil {
		t.Fatal(err)
	}
	defer broker.Process.Kill()

	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		conn, err := net.Dial("tcp", "127.0.0.1:"+port)
		if err == nil {
			conn.Close()
			break
		}
		if time.Now().After(deadline) {
			t.Fatal(err)
		}
	}
	// Linux'ta 127.0.0.2 de bu bilgisayardır; tüm arayüzler dinlenseydi açılırdı.
	if conn, err := net.DialTimeout("tcp", "127.0.0.2:"+port, time.Second); err == nil {
		conn.Close()
		t.Fatal("listens on other addresses too")
	}

	stdin.Close()
	ended := make(chan error, 1)
	go func() { ended <- broker.Wait() }()
	select {
	case err := <-ended:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("still running without stdin")
	}
}
