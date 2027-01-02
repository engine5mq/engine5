package server

import (
	"testing"
	"time"

	"github.com/shamaton/msgpack"
)

func TestDistributeResponsesPreservesIsError(t *testing.T) {
	for _, name := range []string{"error", "success", "omitted"} {
		t.Run(name, func(t *testing.T) {
			incoming := map[string]interface{}{
				"Command":             CtResponse,
				"Content":             "response body",
				"Subject":             "orders",
				"ResponseOfMessageId": "request-1",
			}
			if name != "omitted" {
				incoming["IsError"] = name == "error"
			}
			data, err := msgpack.Marshal(incoming)
			if err != nil {
				t.Fatal(err)
			}
			payload, err := parsePayloadMsgPack(data)
			if err != nil {
				t.Fatal(err)
			}

			requester := retryTestClient(t, "requester")
			responder := retryTestClient(t, "responder")
			op := &MessageOperator{
				exhaust:     &Exhaust{queue: make(chan ExhaustEvent, 10)},
				requestGate: make(chan *RequestGateObject, 1),
				ongoingRequests: map[string]*OngoingRequest{
					"request-1": {targetInstance: requester},
				},
			}
			responder.operator = op
			responder.ReviewPayload(payload)
			op.handleRequestGate(<-op.requestGate)

			got := queuedPayload(t, requester)
			if got.Command != CtResponse || got.IsError != (name == "error") ||
				got.Content != payload.Content || got.Subject != payload.Subject ||
				got.ResponseOfMessageId != payload.ResponseOfMessageId {
				t.Fatalf("unexpected response: %+v", got)
			}
			for _, kind := range []string{KindResponseReceived, KindResponseDelivered} {
				ev := <-op.exhaust.queue
				if ev.Kind != kind || ev.IsError != (name == "error") {
					t.Fatalf("unexpected exhaust event: %+v", ev)
				}
			}
			if len(op.ongoingRequests) != 0 {
				t.Fatal("completed request was not removed")
			}
			if len(requester.writeQueue) != 0 {
				t.Fatal("response was delivered more than once")
			}
		})
	}
}

func waitPayload(t *testing.T, client *ConnectedClient) Payload {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for len(client.writeQueue) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for payload")
		}
		time.Sleep(time.Millisecond)
	}
	return queuedPayload(t, client)
}

func requestTestOperator(t *testing.T, instances ...*ConnectedClient) *MessageOperator {
	t.Helper()
	op := &MessageOperator{
		instances:                     instances,
		exhaust:                       &Exhaust{queue: make(chan ExhaustEvent, 10)},
		requestGate:                   make(chan *RequestGateObject, 10),
		ongoingRequests:               map[string]*OngoingRequest{},
		instanceGroupSelectionIndexes: map[string]*InstanceGroupIndexSelection{},
	}
	done := make(chan struct{})
	go func() { defer close(done); op.LoopRequests() }()
	t.Cleanup(func() { close(op.requestGate); <-done })
	return op
}

// Cevaplanmayan bir istek, sonraki isteklerin ve cevapların işlenmesini engellememeli.
func TestLoopRequestsContinuesWithUnansweredRequest(t *testing.T) {
	requester := retryTestClient(t, "requester")
	requester.listeningSubjects = map[string]bool{}
	responder := retryTestClient(t, "responder")
	op := requestTestOperator(t, requester, responder)

	for _, id := range []string{"unanswered", "answered"} {
		op.addRequest(Message{id: id, targetSubjectName: "orders"}, requester)
		if got := waitPayload(t, responder); got.Command != CtRequest || got.MessageId != id {
			t.Fatalf("unexpected request: %+v", got)
		}
	}
	for _, id := range []string{"answered", "unanswered"} {
		op.respondRequest(Message{ResponseOfMessageId: id})
		if got := waitPayload(t, requester); got.Command != CtResponse || got.ResponseOfMessageId != id {
			t.Fatalf("unexpected response: %+v", got)
		}
	}
}

func TestRequestWithoutTargetGetsSingleError(t *testing.T) {
	requester := retryTestClient(t, "requester")
	op := &MessageOperator{
		exhaust:         &Exhaust{queue: make(chan ExhaustEvent, 10)},
		ongoingRequests: map[string]*OngoingRequest{},
	}
	op.handleRequestGate(&RequestGateObject{by: requester, requestMessage: &Message{id: "r", targetSubjectName: "orders"}})
	if got := queuedPayload(t, requester); got.Command != CtResponseError || got.ResponseOfMessageId != "r" {
		t.Fatalf("unexpected error: %+v", got)
	}
	if len(requester.writeQueue) != 0 || len(op.ongoingRequests) != 0 {
		t.Fatal("error repeated or request left pending")
	}
}

func TestSweepRequests(t *testing.T) {
	waiting, gone := retryTestClient(t, "waiting"), retryTestClient(t, "gone")
	gone.died.Store(true)
	now := time.Now()
	op := &MessageOperator{
		exhaust: &Exhaust{queue: make(chan ExhaustEvent, 10)},
		ongoingRequests: map[string]*OngoingRequest{
			"fresh":        {targetInstance: waiting, expiresAt: now.Add(time.Second)},
			"expired":      {targetInstance: waiting, expiresAt: now},
			"disconnected": {targetInstance: gone, expiresAt: now.Add(time.Second)},
		},
	}
	op.sweepRequests(now)
	if len(op.ongoingRequests) != 1 || op.ongoingRequests["fresh"] == nil {
		t.Fatalf("unexpected pending requests: %v", op.ongoingRequests)
	}
	if got := queuedPayload(t, waiting); got.Command != CtResponseError || got.ResponseOfMessageId != "expired" {
		t.Fatalf("unexpected timeout reply: %+v", got)
	}
	if len(waiting.writeQueue) != 0 {
		t.Fatal("more than one timeout reply")
	}
}
