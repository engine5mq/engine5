package server

import (
	"crypto/tls"
	"engine5/internal/common"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net"
	"os"
	"sync/atomic"
	"time"
)

func Run() {
	cfg := common.GetServerConfig()
	exhaust := NewExhaustFromEnv()
	fmt.Println("Engine5 Alpha - (c) 2026 - Tetakent (H.C.G)")

	port := fmt.Sprintf("%d", cfg.Port)
	address := net.JoinHostPort(cfg.ListenHost, port)
	if cfg.ExitWithStdin {
		go exitWithStdin()
	}

	// Load security configurations
	tlsConfig := LoadTLSConfig()
	authConfig := LoadAuthConfig()
	enableTLS := cfg.EnableTLS

	var ln net.Listener
	var err error
	var serverTLSConf *tls.Config

	if enableTLS {
		serverTLSConf, err = tlsConfig.CreateTLSConfig()
		if err != nil {
			log.Fatalf("Failed to create TLS config: %v", err)
		}
		ln, err = tls.Listen("tcp", address, serverTLSConf)
		if err != nil {
			log.Fatalf("Failed to listen on TLS: %v", err)
		}
		exhaust.Emit(ExhaustEvent{Level: slog.LevelInfo, Kind: KindServerStart, Msg: "Engine5 is starting with TLS enabled"})
	} else {
		ln, err = net.Listen("tcp", address)
		if err != nil {
			log.Fatalf("Failed to listen: %v", err)
		}
		exhaust.Emit(ExhaustEvent{Level: slog.LevelWarn, Kind: KindServerStart, Msg: "Engine5 is starting WITHOUT TLS - not recommended for production"})
	}

	exhaust.Emit(ExhaustEvent{
		Level: slog.LevelInfo, Kind: KindServerStart,
		Msg: fmt.Sprintf("Listening on port %s (TLS: %v, Auth: %v)", port, enableTLS, authConfig.RequireAuth),
	})

	// Egzoz çıkışı (Yol B): etkinse ayrı portta tap sunucusunu başlat.
	var tapTLS *tls.Config
	if cfg.Exhaust.TLSEnabled {
		tapTLS = serverTLSConf
	}
	exhaust.StartTap(tapTLS)

	mainOperator := MessageOperator{
		instances:                     []*ConnectedClient{},
		waiting:                       make(chan Message),
		ongoingRequests:               make(map[string]*OngoingRequest),
		requestGate:                   make(chan *RequestGateObject, 100),
		instanceGroupSelectionIndexes: make(map[string]*InstanceGroupIndexSelection),
		authConfig:                    authConfig,
		maxMessageSize:                cfg.MaxMessageSize,
		exhaust:                       exhaust,
	}

	go mainOperator.LoopMessages()
	go mainOperator.LoopRequests()

	serve(ln, &mainOperator, cfg.MaxConnections, time.Duration(cfg.ConnectionTimeoutSec)*time.Second)
}

// serve, bağlantıları kabul eder ve aynı anda açık olanları maxConnections ile
// sınırlar. Listener kapatılınca döner.
func serve(ln net.Listener, op *MessageOperator, maxConnections int, connectionTimeout time.Duration) {
	var activeConnections atomic.Int64

	for {
		conn, err := ln.Accept()
		if errors.Is(err, net.ErrClosed) {
			return
		}
		if err != nil {
			op.exhaust.Emit(ExhaustEvent{Level: slog.LevelError, Kind: KindServerError, Msg: "Connection accept error", Err: err.Error()})
			continue
		}

		// Check connection limits
		if activeConnections.Load() >= int64(maxConnections) {
			op.exhaust.Emit(ExhaustEvent{Level: slog.LevelWarn, Kind: KindServerError, Msg: "Maximum connections reached, rejecting new connection"})
			conn.Close()
			continue
		}

		// Kullanılmazsa bağlantının kapanacağı süre; her mesajda baştan başlar.
		conn.SetDeadline(time.Now().Add(connectionTimeout))

		op.exhaust.Emit(ExhaustEvent{Level: slog.LevelInfo, Kind: KindClientConnecting, Remote: conn.RemoteAddr().String(), Msg: "Incoming connection"})
		activeConnections.Add(1)
		go func() {
			defer activeConnections.Add(-1)
			handleConnection(conn, op, connectionTimeout)
		}()
	}
}

// handleConnection, bağlantı bitene kadar bloklanır ve soketi kapatır.
func handleConnection(conn net.Conn, op *MessageOperator, idleTimeout time.Duration) {
	connCl := &ConnectedClient{
		writeQueue:  make(chan []byte, 100),
		done:        make(chan struct{}),
		authClient:  nil, // Sonradan atanacak
		idleTimeout: idleTimeout,
	}
	connCl.died.Store(true) // CONNECT tamamlanınca false olur

	// Create authenticated wrapper
	authClient := &AuthenticatedClient{
		ConnectedClient: connCl,
		IsAuth:          false,
	}

	if op.authConfig.RequireAuth {
		authClient.RateLimiter = NewRateLimiter(60) // Default rate limit
	}

	connCl.authClient = authClient
	connCl.SetConnection(conn)
	connCl.SetOperator(op)

	// Die, CONNECT tamamlanmamışsa soketi kapatmaz; burada her durumda kapatılır.
	defer conn.Close()
	defer close(connCl.done)
	go connCl.WriterLoop()
	connCl.ReaderLoop()
}

// exitWithStdin, broker'ı başlatan program kapandığında onun da kapanmasını
// sağlar. Başlatan program aniden sonlansa bile stdin'i kapanır.
func exitWithStdin() {
	_, _ = io.Copy(io.Discard, os.Stdin)
	os.Exit(0)
}
