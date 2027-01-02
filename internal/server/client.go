package server

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

type ConnectedClient struct {
	instanceName      string
	connection        net.Conn
	died              atomic.Bool
	subjectsMu        sync.RWMutex // listeningSubjects'i korur
	listeningSubjects map[string]bool
	operator          *MessageOperator
	writeQueue        chan []byte
	done              chan struct{} // bağlantı bitince kapanır, WriterLoop'u durdurur
	instanceGroup     string
	authClient        *AuthenticatedClient
	// idleTimeout, kullanılmayan bağlantının ne kadar açık kalacağıdır. 0 ise süre uzatılmaz.
	idleTimeout time.Duration
}

// extendDeadline, bağlantı kullanıldıkça süresini baştan başlatır. Henüz kabul
// edilmemiş (CONNECT'i geçmemiş) bağlantıların süresi uzamaz.
func (connCl *ConnectedClient) extendDeadline() {
	if connCl.idleTimeout > 0 && !connCl.died.Load() {
		connCl.connection.SetDeadline(time.Now().Add(connCl.idleTimeout))
	}
}

func (connCl *ConnectedClient) SetOperator(operator *MessageOperator) {
	connCl.operator = operator

}

func (connCl *ConnectedClient) SetConnection(conn net.Conn) {
	connCl.connection = conn
	connCl.listeningSubjects = map[string]bool{}

}

// setIdentity, client'ın adını ve grubunu belirler. Client listeye girdikten
// sonra çağrılmamalıdır.
func (connCl *ConnectedClient) setIdentity(name, group string) {
	if group == "" {
		group = name
	}
	if name == "" {
		name = uuid.NewString()
	}
	connCl.instanceName = name
	connCl.instanceGroup = group
}

func (connCl *ConnectedClient) BeSureConnection(payload Payload) {
	if connCl == nil {
		return
	}

	if connCl.authClient == nil {
		connCl.authClient = &AuthenticatedClient{ConnectedClient: connCl}
	}

	// Check authentication if required
	if connCl.operator != nil && connCl.operator.authConfig != nil && connCl.operator.authConfig.RequireAuth {
		if payload.AuthKey == "" {
			connCl.Write(Payload{
				Command: CtConnectError,
				Content: "Authentication required: auth key missing",
			})
			if connCl.operator != nil && connCl.operator.exhaust != nil {
				connCl.operator.exhaust.Emit(ExhaustEvent{Level: slog.LevelWarn, Kind: KindAuthRejected, Msg: "Connection rejected: auth key missing"})
			}
			connCl.Die()
			return
		}

		// Determine client ID
		clientID := payload.InstanceId
		if clientID == "" {
			clientID = "default"
		}

		// Validate auth key
		permissions, err := connCl.operator.authConfig.ValidateAuthKey(payload.AuthKey, clientID)
		if err != nil {
			connCl.Write(Payload{
				Command: CtConnectError,
				Content: "Authentication failed: " + err.Error(),
			})
			if connCl.operator != nil && connCl.operator.exhaust != nil {
				connCl.operator.exhaust.Emit(ExhaustEvent{Level: slog.LevelWarn, Kind: KindAuthRejected, Instance: clientID, Msg: "Connection rejected", Err: err.Error()})
			}
			connCl.Die()
			return
		}

		// Set up authenticated client
		connCl.authClient.IsAuth = true
		connCl.authClient.Token = &AuthToken{
			ClientID:    clientID,
			Permissions: permissions,
			IssuedAt:    time.Now(),
			// ExpiresAt yok: oturum bağlantı ile biter. Ayrı bir süre, açık
			// kalan bağlantının isteklerinin reddedilmesine yol açardı.
		}
		connCl.authClient.RateLimiter = nil // negatif değer: sınırsız
		if permissions.RateLimit >= 0 {
			connCl.authClient.RateLimiter = NewRateLimiter(permissions.RateLimit)
		}
		if connCl.operator != nil && connCl.operator.exhaust != nil {
			connCl.operator.exhaust.Emit(ExhaustEvent{Level: slog.LevelInfo, Kind: KindAuthOk, Instance: clientID, Msg: "Client authenticated successfully"})
		}
	}

	if connCl.operator != nil {
		connCl.operator.addConnectedClient(connCl, payload.InstanceId, payload.InstanceGroup)
	} else {
		connCl.setIdentity(payload.InstanceId, payload.InstanceGroup)
	}
	backPayload := Payload{Command: CtConnectSuccess, InstanceId: connCl.instanceName, InstanceGroup: connCl.instanceGroup}
	connCl.died.Store(false)
	connCl.Write(backPayload)
	if connCl.operator != nil && connCl.operator.exhaust != nil {
		connCl.operator.exhaust.Emit(ExhaustEvent{Level: slog.LevelInfo, Kind: KindClientConnected, Instance: connCl.instanceName, Group: connCl.instanceGroup, Msg: "Client connected"})
	}
}

func (connCl *ConnectedClient) ReviewPayload(pl Payload) {
	if err := connCl.AuthorizePayload(pl); err != nil {
		connCl.Write(Payload{
			Command:   CtUnauthorized,
			Content:   err.Error(),
			Subject:   pl.Subject,
			MessageId: pl.MessageId,
		})
		return
	}

	switch pl.Command {
	case CtConnect:
		connCl.BeSureConnection(pl)
	case CtClose:
		connCl.operator.exhaust.Emit(ExhaustEvent{Level: slog.LevelInfo, Kind: KindClientClosing, Instance: connCl.instanceName, Msg: "Client is closing"})
		connCl.Die()
	case CtListen:
		connCl.operator.exhaust.Emit(ExhaustEvent{Level: slog.LevelInfo, Kind: KindClientListen, Instance: connCl.instanceName, Subject: pl.Subject, Msg: "Client is listening subject"})
		connCl.Listen(pl.Subject)
		connCl.Write(Payload{Command: CtRecieved, Subject: pl.Subject})
	case CtEvent:
		connCl.operator.exhaust.Emit(ExhaustEvent{Level: slog.LevelDebug, Kind: KindEventReceived, Instance: connCl.instanceName, Subject: pl.Subject, MessageId: pl.MessageId, Content: pl.Content, Msg: "Client sent an event"})
		msg := MessageFromPayload(pl)
		connCl.operator.addEvent(msg)
		connCl.Write(Payload{Command: CtRecieved, MessageId: msg.id, Subject: msg.targetSubjectName})
	case CtRetryEvent:
		if pl.Subject == "" || pl.MessageId == "" || pl.OriginalMessageId == "" {
			connCl.Write(Payload{Command: CtRetryError, MessageId: pl.MessageId, Subject: pl.Subject, Content: "Retry requires subject, messageId and originalMessageId"})
			return
		}
		msg := MessageFromPayload(pl)
		msg.retrySender = connCl
		connCl.operator.addEvent(msg)
	case CtConsumingSuccess:
		connCl.operator.exhaust.Emit(ExhaustEvent{Level: slog.LevelDebug, Kind: KindConsumingSuccess, Instance: connCl.instanceName, Group: connCl.instanceGroup, Subject: pl.Subject, MessageId: pl.MessageId, Content: pl.Content, Msg: "Client consumed a message successfully"})
	case CtConsumingError:
		connCl.operator.exhaust.Emit(ExhaustEvent{Level: slog.LevelError, Kind: KindConsumingError, Instance: connCl.instanceName, Group: connCl.instanceGroup, Subject: pl.Subject, MessageId: pl.MessageId, Content: pl.Content, Msg: "Client failed to consume a message"})
	case CtRequest:
		connCl.operator.exhaust.Emit(ExhaustEvent{Level: slog.LevelDebug, Kind: KindRequestReceived, Instance: connCl.instanceName, Subject: pl.Subject, MessageId: pl.MessageId, Content: pl.Content, Msg: "Client sent a request"})
		msg := MessageFromPayload(pl)
		connCl.operator.addRequest(msg, connCl)
		connCl.Write(Payload{Command: CtRecieved, MessageId: msg.id, Subject: msg.targetSubjectName})

	case CtResponse:
		connCl.operator.exhaust.Emit(ExhaustEvent{Level: slog.LevelDebug, Kind: KindResponseReceived, Instance: connCl.instanceName, MessageId: pl.ResponseOfMessageId, Content: pl.Content, IsError: pl.IsError, Msg: "Client responded a request"})
		msg := MessageFromPayload(pl)
		connCl.operator.respondRequest(msg)
		connCl.Write(Payload{Command: CtRecieved, MessageId: msg.id, Subject: msg.targetSubjectName})
	}

}

func (connCl *ConnectedClient) Write(pl Payload) {
	if err := connCl.queuePayload(pl); err != nil && connCl != nil && connCl.operator != nil && connCl.operator.exhaust != nil {
		connCl.operator.exhaust.Emit(ExhaustEvent{Level: slog.LevelWarn, Kind: KindInternalError, Instance: connCl.instanceName, Msg: "Failed to queue payload", Err: err.Error()})
	}
}

func (connCl *ConnectedClient) queuePayload(pl Payload) error {
	if connCl == nil || connCl.connection == nil || connCl.died.Load() || connCl.writeQueue == nil {
		return fmt.Errorf("client is not connected")
	}

	json, err := pl.toMsgPak()
	if err != nil {
		return fmt.Errorf("encode payload: %w", err)
	}

	select {
	case connCl.writeQueue <- json:
		return nil
	default:
		return fmt.Errorf("write queue full")
	}
}

// WriterLoop, kuyruktaki mesajları sokete yazar; bağlantı bitince döner.
func (connCl *ConnectedClient) WriterLoop() {
	for {
		select {
		case data := <-connCl.writeQueue:
			// Sadece dinleyen clientlar için: event teslimi de kullanımdır.
			connCl.extendDeadline()
			// Length-prefix zaten toMsgPak() içinde eklendi
			if _, err := connCl.connection.Write(data); err != nil {
				// Soketi kapatmak ReaderLoop'u da sonlandırır.
				connCl.connection.Close()
				return
			}
		case <-connCl.done:
			return
		}
	}
}

func (connCl *ConnectedClient) ReaderLoop() {
	defer connCl.Die()
	reader := bufio.NewReader(connCl.connection)

	for {
		data, err := readFrame(reader, connCl.operator.maxMessageSize)
		if err != nil {
			connCl.emitReadError(err)
			return
		}

		pl, err := parsePayloadMsgPack(data)
		if err != nil {
			connCl.operator.exhaust.Emit(ExhaustEvent{Level: slog.LevelError, Kind: KindParseError, Instance: connCl.instanceName, Msg: "Error while parsing payload", Err: err.Error()})
			continue
		}
		connCl.ReviewPayload(pl)
		if connCl.died.Load() {
			return
		}
		connCl.extendDeadline()
	}
}

// emitReadError, okuma döngüsünü bitiren hatayı exhaust'a yazar.
func (connCl *ConnectedClient) emitReadError(err error) {
	ev := ExhaustEvent{Level: slog.LevelWarn, Kind: KindProtocolError, Instance: connCl.instanceName}
	switch {
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF), errors.Is(err, net.ErrClosed):
		ev.Level, ev.Kind, ev.Msg = slog.LevelInfo, KindClientClosing, "Connection closed by client"
	case errors.Is(err, errMessageTooLarge):
		ev.Msg, ev.Err = "Message exceeds the size limit, closing connection", err.Error()
	case err.Error() == "tls: first record does not look like a TLS handshake":
		// Genellikle TLS olmayan bir client TLS bekleyen sunucuya bağlanınca oluşur.
		ev.Msg = "Non-TLS connection to TLS server, closing connection"
	case err.Error() == "remote error: handshake failure":
		ev.Msg = "TLS handshake failure, closing connection"
	default:
		ev.Level, ev.Msg, ev.Err = slog.LevelError, "Error reading message", err.Error()
	}
	connCl.operator.exhaust.Emit(ev)
}

func (connCl *ConnectedClient) Listen(subjectName string) {
	connCl.subjectsMu.Lock()
	defer connCl.subjectsMu.Unlock()
	connCl.listeningSubjects[subjectName] = true
}

func (connCl *ConnectedClient) IsListening(subjectName string) bool {
	connCl.subjectsMu.RLock()
	defer connCl.subjectsMu.RUnlock()
	return connCl.listeningSubjects[subjectName]
}

/**
* Client bağlantısını sonlandırır
 */
func (connCl *ConnectedClient) Die() {
	if connCl == nil || connCl.connection == nil || connCl.died.Load() {
		return
	}

	defer connCl.connection.Close()
	if connCl.operator != nil {
		defer connCl.operator.removeConnectedClient(connCl)
		if connCl.operator.exhaust != nil {
			defer connCl.operator.exhaust.Emit(ExhaustEvent{Level: slog.LevelInfo, Kind: KindClientClosed, Instance: connCl.instanceName, Msg: "Client has been closed"})
		}
	}
	connCl.died.Store(true)
}
