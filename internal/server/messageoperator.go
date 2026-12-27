package server

import (
	"log/slog"

	"github.com/google/uuid"
)

type RequestGateObject struct {
	by              *ConnectedClient
	requestMessage  *Message
	responseMessage *Message
}

type OngoingRequest struct {
	targetInstance *ConnectedClient
	requestMessage *Message
}

type InstanceGroupIndexSelection struct {
	index int
}

type MessageOperator struct {
	instances                     []*ConnectedClient
	waiting                       chan Message
	requestGate                   chan *RequestGateObject
	ongoingRequests               map[string]*OngoingRequest
	instanceGroupSelectionIndexes map[string]*InstanceGroupIndexSelection
	clientConnectionQueue         *TaskQueue
	authConfig                    *AuthConfig
	exhaust                       *Exhaust
}

// LoopMessages listens for event messages and publishes them.
func (op *MessageOperator) LoopMessages() {
	for eventMsg := range op.waiting {
		op.PublishEventMessage(eventMsg)
	}
}

// LoopRequests, requestGate'e gelen istek ve cevapları sırayla işler. Kanal
// boşken bloklanır; bekleyen istek olması döngüyü döndürmez. ongoingRequests'e
// yalnızca bu goroutine erişir.
func (op *MessageOperator) LoopRequests() {
	for incoming := range op.requestGate {
		op.handleRequestGate(incoming)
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
	for _, instance := range op.instances {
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

	op.ongoingRequests[message.id] = &OngoingRequest{targetInstance: requester, requestMessage: message}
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

// addConnectedClient adds a new client, ensuring unique instance names.
func (op *MessageOperator) addConnectedClient(client *ConnectedClient) {
	op.clientConnectionQueue.Enqueue(func() {
		for _, existInstance := range op.instances {
			if client.instanceName == existInstance.instanceName {
				oldName := client.instanceName
				client.instanceName = client.instanceName + uuid.NewString()
				op.exhaust.Emit(ExhaustEvent{Level: slog.LevelWarn, Kind: KindClientRenamed, Instance: client.instanceName, Msg: "Duplicate instance name, renamed", Err: "old=" + oldName})
			}
		}
		op.instances = append(op.instances, client)
		client.SetOperator(op)
	})

}

// removeConnectedClient removes a client by its instance name.
func (op *MessageOperator) removeConnectedClient(clientId string) {
	op.clientConnectionQueue.Enqueue(func() {

		var instances []*ConnectedClient
		for _, inst := range op.instances {
			if inst.instanceName != clientId {
				instances = append(instances, inst)
			}
		}
		op.instances = instances
	})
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
	for _, instance := range op.instances {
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
	for _, instance := range op.instances {
		if instance == nil || instance.died || instance.connection == nil ||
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
