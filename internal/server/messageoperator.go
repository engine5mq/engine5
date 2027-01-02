package server

import (
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	// requestTimeout, broker'ın bir isteğin cevabını en fazla ne kadar beklediğidir.
	requestTimeout       = 5 * time.Minute
	requestSweepInterval = 30 * time.Second
)

type RequestGateObject struct {
	by              *ConnectedClient
	requestMessage  *Message
	responseMessage *Message
}

type OngoingRequest struct {
	targetInstance *ConnectedClient
	subject        string
	expiresAt      time.Time
}

type InstanceGroupIndexSelection struct {
	index int
}

type MessageOperator struct {
	// instancesMu, instances listesini korur. Listedeki clientların adı ve grubu
	// değişmez. Okuyanlar connectedInstances kullanır.
	instancesMu                   sync.RWMutex
	instances                     []*ConnectedClient
	waiting                       chan Message
	requestGate                   chan *RequestGateObject
	ongoingRequests               map[string]*OngoingRequest
	instanceGroupSelectionIndexes map[string]*InstanceGroupIndexSelection
	authConfig                    *AuthConfig
	maxMessageSize                int // byte; 0 ise defaultMaxMessageSize
	exhaust                       *Exhaust
}

// LoopMessages listens for event messages and publishes them.
func (op *MessageOperator) LoopMessages() {
	for eventMsg := range op.waiting {
		op.PublishEventMessage(eventMsg)
	}
}

// LoopRequests, requestGate'e gelen istek ve cevapları sırayla işler ve
// cevaplanmayan eski istekleri düzenli olarak temizler. ongoingRequests'e
// yalnızca bu goroutine erişir.
func (op *MessageOperator) LoopRequests() {
	ticker := time.NewTicker(requestSweepInterval)
	defer ticker.Stop()
	for {
		select {
		case incoming, ok := <-op.requestGate:
			if !ok {
				return
			}
			op.handleRequestGate(incoming)
		case now := <-ticker.C:
			op.sweepRequests(now)
		}
	}
}

// sweepRequests, isteyeni kopmuş veya süresi dolmuş istekleri siler. Süresi
// dolanlarda isteyene RESPONSE_ERROR gönderir.
func (op *MessageOperator) sweepRequests(now time.Time) {
	for id, request := range op.ongoingRequests {
		requester := request.targetInstance
		if requester.died.Load() {
			delete(op.ongoingRequests, id)
			continue
		}
		if now.Before(request.expiresAt) {
			continue
		}
		delete(op.ongoingRequests, id)
		requester.Write(Payload{
			Command:             CtResponseError,
			Content:             "The request was not answered in time.",
			Subject:             request.subject,
			ResponseErrorSide:   CtResponseErrorSideE5,
			ResponseOfMessageId: id,
		})
		op.exhaust.Emit(ExhaustEvent{Level: slog.LevelWarn, Kind: KindInternalError, Instance: requester.instanceName, Subject: request.subject, MessageId: id, Msg: "Request was not answered in time"})
	}
}

func (op *MessageOperator) handleRequestGate(incoming *RequestGateObject) {
	switch {
	case incoming == nil:
		return
	case incoming.requestMessage != nil:
		op.routeRequest(incoming.by, incoming.requestMessage)
	case incoming.responseMessage != nil:
		op.deliverResponse(incoming.responseMessage)
	}
}

// deliverResponse, isteği cevaplayan clienttan gelen cevabı isteği yapan cliente iletir.
func (op *MessageOperator) deliverResponse(message *Message) {
	ongoingReq, exists := op.ongoingRequests[message.ResponseOfMessageId]
	if !exists || ongoingReq.targetInstance == nil {
		return
	}
	ongoingReq.targetInstance.Write(Payload{
		Command:             CtResponse,
		Content:             message.content,
		Subject:             message.targetSubjectName,
		ResponseOfMessageId: message.ResponseOfMessageId,
		IsError:             message.isError,
	})
	op.exhaust.Emit(ExhaustEvent{Level: slog.LevelDebug, Kind: KindResponseDelivered, Instance: ongoingReq.targetInstance.instanceName, Subject: message.targetSubjectName, MessageId: message.ResponseOfMessageId, Content: message.content, IsError: message.isError, Msg: "Response delivered to requester"})
	// TODO: tamamlandıysa (ya da bilgi verilmemişse) sil, tamamlanmadıysa akıtmaya devam et
	// if message.completed
	delete(op.ongoingRequests, message.ResponseOfMessageId)
}

// routeRequest, isteği uygun clientlardan birine yollar; uygun client yoksa
// isteği yapana RESPONSE_ERROR döner.
func (op *MessageOperator) routeRequest(requester *ConnectedClient, message *Message) {
	if requester == nil {
		return
	}

	var relatedInstances []*ConnectedClient
	for _, instance := range op.connectedInstances() {
		if instance == nil {
			continue
		}
		hasSubject := instance.IsListening(message.targetSubjectName)
		filteringInstanceGroup := (message.targetInstanceGroupName == "") || message.targetInstanceGroupName == instance.instanceGroup
		if hasSubject && filteringInstanceGroup {
			relatedInstances = append(relatedInstances, instance)
		}
	}

	if len(relatedInstances) == 0 {
		requester.Write(Payload{
			Command:             CtResponseError,
			Content:             "No clients matching the criteria were found. Check if there are any clients listening the subject and matching the instance group.",
			ResponseErrorSide:   CtResponseErrorSideClient,
			ResponseOfMessageId: message.id,
		})
		op.exhaust.Emit(ExhaustEvent{Level: slog.LevelWarn, Kind: KindRequestNoTarget, Subject: message.targetSubjectName, MessageId: message.id, Msg: "No client matched the request criteria"})
		return
	}

	op.ongoingRequests[message.id] = &OngoingRequest{
		targetInstance: requester,
		subject:        message.targetSubjectName,
		expiresAt:      time.Now().Add(requestTimeout),
	}
	isi := op.SelectIndex(message.targetSubjectName+"_"+message.targetInstanceGroupName, len(relatedInstances))
	instance := relatedInstances[isi]
	instance.Write(Payload{
		Command:   CtRequest,
		Content:   message.content,
		MessageId: message.id,
		Subject:   message.targetSubjectName,
	})
	op.exhaust.Emit(ExhaustEvent{Level: slog.LevelDebug, Kind: KindRequestRouted, Instance: instance.instanceName, Subject: message.targetSubjectName, MessageId: message.id, Content: message.content, Msg: "Request routed to client"})
}

// SelectIndex returns the next index for round-robin selection.
func (op *MessageOperator) SelectIndex(mappingName string, maxLength int) int {
	indexInfo, hasIndex := op.instanceGroupSelectionIndexes[mappingName]
	if !hasIndex {
		op.instanceGroupSelectionIndexes[mappingName] = &InstanceGroupIndexSelection{index: 0}
		return 0
	}
	newIndex := (indexInfo.index + 1) % maxLength
	op.instanceGroupSelectionIndexes[mappingName].index = newIndex
	return newIndex
}

// addRequest queues a new request.
func (op *MessageOperator) addRequest(message Message, clientRequesting *ConnectedClient) {
	op.requestGate <- &RequestGateObject{by: clientRequesting, requestMessage: &message}
}

// respondRequest queues a response to a request.
func (op *MessageOperator) respondRequest(messageIncoming Message) {
	op.requestGate <- &RequestGateObject{responseMessage: &messageIncoming}
}

// connectedInstances, o anki client listesini döner. Liste yerinde
// değiştirilmediği için kilitsiz gezilebilir.
func (op *MessageOperator) connectedInstances() []*ConnectedClient {
	op.instancesMu.RLock()
	defer op.instancesMu.RUnlock()
	return op.instances
}

// addConnectedClient, CONNECT gönderen client'a adını ve grubunu verip listeye
// ekler. Ad boşsa UUID üretilir, kullanımdaysa sonuna UUID eklenir. Zaten
// listede olan client'ın adı ve grubu değişmez.
func (op *MessageOperator) addConnectedClient(client *ConnectedClient, name, group string) {
	op.instancesMu.Lock()
	defer op.instancesMu.Unlock()

	taken := false
	for _, instance := range op.instances {
		if instance == client {
			return
		}
		taken = taken || instance.instanceName == name
	}

	client.setIdentity(name, group)
	if name != "" && taken {
		client.instanceName = name + "-" + uuid.NewString()
		op.exhaust.Emit(ExhaustEvent{Level: slog.LevelWarn, Kind: KindClientRenamed, Instance: client.instanceName, Group: client.instanceGroup, Msg: "Duplicate instance name, renamed", Err: "old=" + name})
	}
	op.instances = append(op.instances, client)
}

// removeConnectedClient, yalnızca verilen client'ı listeden çıkarır.
func (op *MessageOperator) removeConnectedClient(client *ConnectedClient) {
	op.instancesMu.Lock()
	defer op.instancesMu.Unlock()

	instances := make([]*ConnectedClient, 0, len(op.instances))
	for _, instance := range op.instances {
		if instance != client {
			instances = append(instances, instance)
		}
	}
	op.instances = instances
}

// addEvent queues an event message.
func (op *MessageOperator) addEvent(msg Message) {
	op.waiting <- msg
}

// PublishEventMessage sends an event message to all relevant clients.
func (op *MessageOperator) PublishEventMessage(msg Message) {
	if msg.commandType == CtRetryEvent {
		op.publishRetry(msg)
		return
	}
	sentGroups := make(map[string]bool)
	delivered := false
	for _, instance := range op.connectedInstances() {
		if instance == nil {
			continue
		}

		if instance.instanceGroup != "" {
			if sentGroups[instance.instanceGroup] {
				continue
			}
		}
		if instance.IsListening(msg.targetSubjectName) {
			pl := Payload{
				Command:   msg.commandType,
				Content:   msg.content,
				Subject:   msg.targetSubjectName,
				MessageId: msg.id,
			}
			instance.Write(pl)
			delivered = true
			op.exhaust.Emit(ExhaustEvent{Level: slog.LevelDebug, Kind: KindEventDelivered, Instance: instance.instanceName, Group: instance.instanceGroup, Subject: msg.targetSubjectName, MessageId: msg.id, Content: msg.content, Msg: "Event delivered to client"})
			if instance.instanceGroup != "" {
				sentGroups[instance.instanceGroup] = true
			}
		}
	}
	if !delivered {
		op.exhaust.Emit(ExhaustEvent{Level: slog.LevelDebug, Kind: KindEventNoListener, Subject: msg.targetSubjectName, MessageId: msg.id, Msg: "Event had no listeners"})
	}
}

// retryCandidates lists live listeners of the target group, the preferred
// instance (if connected) first.
func (op *MessageOperator) retryCandidates(msg Message) []*ConnectedClient {
	var preferred, others []*ConnectedClient
	for _, instance := range op.connectedInstances() {
		if instance == nil || instance.died.Load() || instance.connection == nil ||
			instance.instanceGroup != msg.targetInstanceGroupName || !instance.IsListening(msg.targetSubjectName) {
			continue
		}
		if msg.targetInstanceName != "" && instance.instanceName == msg.targetInstanceName {
			preferred = append(preferred, instance)
		} else {
			others = append(others, instance)
		}
	}
	return append(preferred, others...)
}

func (op *MessageOperator) publishRetry(msg Message) {
	reply := Payload{Command: CtRetryNoTarget, MessageId: msg.id, Subject: msg.targetSubjectName}
	for _, instance := range op.retryCandidates(msg) {
		err := instance.queuePayload(Payload{
			Command: CtEvent, Subject: msg.targetSubjectName, Content: msg.content,
			MessageId: msg.id, OriginalMessageId: msg.originalMessageId,
		})
		if err != nil {
			reply.Command = CtRetryError
			reply.Content = err.Error()
			op.exhaust.Emit(ExhaustEvent{Level: slog.LevelWarn, Kind: KindInternalError, Instance: instance.instanceName,
				Group: instance.instanceGroup, Subject: msg.targetSubjectName, MessageId: msg.id, Err: err.Error(), Msg: "Retry could not be queued"})
			continue
		}
		reply.Command = CtRetryAccepted
		reply.Content = ""
		op.exhaust.Emit(ExhaustEvent{Level: slog.LevelDebug, Kind: KindEventDelivered, Instance: instance.instanceName,
			Group: instance.instanceGroup, Subject: msg.targetSubjectName, MessageId: msg.id,
			OriginalMessageId: msg.originalMessageId, Content: msg.content, Msg: "Retry delivered to client"})
		break
	}
	if msg.retrySender != nil {
		msg.retrySender.Write(reply)
	}
}
