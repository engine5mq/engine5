package aes

import (
	"context"
	"errors"
	"strings"
	"testing"
)

const lotus = "lotus"

func newTargetFixture(t *testing.T, fields string) *fixture {
	t.Helper()
	f := newFixture(t, "")
	rules, err := ReadRules(strings.NewReader(`{"rules":[{"event_subject_key":{"regex":".*"}}],
		"target_rules":[{"event_subject_key":"order.created","target_groups":["lotus"]` + fields + `}]}`))
	if err != nil {
		t.Fatal(err)
	}
	f.processor = NewProcessor(f.store, rules, f.publisher)
	return f
}

func (f *fixture) tap(ev TapEvent) {
	f.t.Helper()
	ev.Subject = "order.created"
	ev.Level = "INFO"
	if err := f.processor.Handle(context.Background(), ev, f.now); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) received(id string) {
	f.tap(TapEvent{Kind: "EVENT_RECEIVED", MessageId: id, Instance: "shop-1", Content: `{"order":42}`})
}

func (f *fixture) state(id string) string {
	f.t.Helper()
	d := f.delivery(id, lotus)
	if d == nil {
		return ""
	}
	return d.State
}

func TestTargetRetriesOfflineGroupWhileOthersReceive(t *testing.T) {
	f := newTargetFixture(t, `,"target_instance":"lotus-1","try_after":10,"remove_successful_timeout":0`)
	f.received("original")
	if f.state("original") != StateAwaitingDelivery {
		t.Fatalf("expected awaiting_delivery, got %q", f.state("original"))
	}
	// Another group receives the event, so the broker emits no EVENT_NO_LISTENER.
	f.event("EVENT_DELIVERED", "original", "notify")
	f.tick(4)
	if f.state("original") != StateAwaitingDelivery {
		t.Fatal("grace expired early")
	}
	f.tick(1)
	if d := f.delivery("original", lotus); d.State != StatePending || d.LastError != reasonNotDelivered {
		t.Fatalf("missed delivery not scheduled: %+v", d)
	}
	f.tick(10)
	if len(f.publisher.messages) != 1 {
		t.Fatalf("expected one retry, got %d", len(f.publisher.messages))
	}
	retry := f.publisher.messages[0]
	if retry.Group != lotus || retry.Instance != "lotus-1" || retry.OriginalMessageID != "original" ||
		retry.Content != `{"order":42}` || retry.MessageID == "original" {
		t.Fatalf("invalid retry: %+v", retry)
	}
	f.tap(TapEvent{Kind: "EVENT_DELIVERED", MessageId: retry.MessageID, OriginalMessageId: "original",
		Group: lotus, Instance: "lotus-2"})
	if d := f.delivery("original", lotus); d.State != StateAwaiting || d.Instance != "lotus-2" {
		t.Fatalf("retry delivery not recorded: %+v", d)
	}
	f.tap(TapEvent{Kind: "CONSUMING_SUCCESS", MessageId: retry.MessageID, Group: lotus, Instance: "lotus-2"})
	if f.state("original") != StateSucceeded {
		t.Fatal("retry success not recorded")
	}
	if f.delivery("original", "notify") == nil {
		t.Fatal("other group lost its normal rule tracking")
	}
}

func TestTargetNoListenerFailsWithoutWaitingGrace(t *testing.T) {
	f := newTargetFixture(t, `,"try_after":10,"delivery_grace":60`)
	f.received("original")
	f.tap(TapEvent{Kind: "EVENT_NO_LISTENER", MessageId: "original"})
	if f.state("original") != StatePending {
		t.Fatalf("no listener did not fail delivery: %q", f.state("original"))
	}
	f.publisher.err = ErrNoTarget
	f.tick(10)
	if d := f.delivery("original", lotus); d.State != StatePending || d.RetryCount != 0 {
		t.Fatalf("offline target consumed retry count: %+v", d)
	}
}

func TestTargetDeliveredInTimeOrLate(t *testing.T) {
	f := newTargetFixture(t, `,"try_after":10`)
	f.received("on-time")
	f.event("EVENT_DELIVERED", "on-time", lotus)
	f.received("late")
	f.tick(5)
	if f.state("late") != StatePending {
		t.Fatal("grace did not expire")
	}
	f.event("EVENT_DELIVERED", "late", lotus)
	f.tick(100)
	if f.state("on-time") != StateAwaiting || f.state("late") != StateAwaiting || len(f.publisher.messages) != 0 {
		t.Fatalf("delivered events were retried: %d retries", len(f.publisher.messages))
	}
}

func TestTargetMaxPendingStopsRetries(t *testing.T) {
	f := newTargetFixture(t, `,"try_after":10,"max_pending":25,"remove_failed_timeout":5`)
	f.publisher.err = ErrNoTarget
	f.received("original")
	f.tap(TapEvent{Kind: "EVENT_NO_LISTENER", MessageId: "original"})
	f.tick(10)
	f.tick(10)
	if len(f.publisher.messages) != 2 {
		t.Fatalf("expected two rejected retries, got %d", len(f.publisher.messages))
	}
	f.tick(5)
	d := f.delivery("original", lotus)
	if d == nil || d.State != StateExhausted || !strings.HasPrefix(d.LastError, "max_pending exceeded") {
		t.Fatalf("max_pending did not stop retries: %+v", d)
	}
	f.tick(5)
	if f.delivery("original", lotus) != nil || f.count("aes_attempt") != 0 || f.count("aes_event_tap") != 0 {
		t.Fatal("expired target delivery was not cleaned with its logs")
	}
}

func TestTargetRuleOwnsGroupWhenReceivedLogMissed(t *testing.T) {
	f := newTargetFixture(t, `,"target_instance":"lotus-1","try_after":7`)
	f.event("EVENT_DELIVERED", "original", lotus)
	d := f.delivery("original", lotus)
	if d == nil || d.State != StateAwaiting || d.TargetInstance != "lotus-1" {
		t.Fatalf("target rule not applied: %+v", d)
	}
	f.event("CONSUMING_ERROR", "original", lotus)
	f.tick(7)
	if len(f.publisher.messages) != 1 || f.publisher.messages[0].Instance != "lotus-1" {
		t.Fatal("target policy not used for retry")
	}
}

func TestTargetRulesValidation(t *testing.T) {
	for _, rule := range []string{
		`{"event_subject_key":"x"}`,
		`{"event_subject_key":"x","target_groups":[]}`,
		`{"event_subject_key":"x","target_groups":[""]}`,
		`{"event_subject_key":"x","target_groups":["a","a"]}`,
		`{"event_subject_key":"x","target_groups":["a","b"],"target_instance":"a-1"}`,
		`{"event_subject_key":"x","target_groups":["a"],"delivery_grace":0}`,
		`{"event_subject_key":"x","target_groups":["a"],"max_pending":-1}`,
		`{"event_subject_key":"x","target_groups":["a"],"instance_group":"a"}`,
		`{"event_subject_key":"x","target_groups":["a"],"on_consumption_timeout":"x"}`,
	} {
		if _, err := ReadRules(strings.NewReader(`{"rules":[],"target_rules":[` + rule + `]}`)); err == nil {
			t.Errorf("accepted invalid target rule %s", rule)
		}
	}
	rules, err := ReadRules(strings.NewReader(`{"target_rules":[{"event_subject_key":"x","target_groups":["a"]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	r := rules.MatchTarget("x")
	if r == nil || r.DeliveryGrace != 5 || r.MaxPending != 0 || r.RemoveSuccessfulTimeout != 3600 ||
		r.OnConsumptionTimeout != "keep" || rules.MatchTarget("y") != nil {
		t.Fatalf("incorrect target defaults: %+v", r)
	}
}

func TestRejectedRetriesDoNotAccumulateAttempts(t *testing.T) {
	f := newTargetFixture(t, `,"try_after":10`)
	f.received("original")
	f.tap(TapEvent{Kind: "EVENT_NO_LISTENER", MessageId: "original"})
	f.publisher.err = ErrNoTarget
	for i := 0; i < 5; i++ {
		f.tick(10)
	}
	if len(f.publisher.messages) != 5 || f.count("aes_attempt") != 1 {
		t.Fatalf("rejected retries kept mappings: %d retries, %d attempts",
			len(f.publisher.messages), f.count("aes_attempt"))
	}
	// An ambiguous failure may have reached the consumer: its mapping stays.
	f.publisher.err = errors.New("connection reset after write")
	f.tick(10)
	last := f.publisher.messages[len(f.publisher.messages)-1]
	if f.count("aes_attempt") != 2 {
		t.Fatalf("ambiguous attempt mapping removed: %d attempts", f.count("aes_attempt"))
	}
	f.tap(TapEvent{Kind: "CONSUMING_SUCCESS", MessageId: last.MessageID, Group: lotus, Instance: "lotus-1"})
	if f.state("original") != StateSucceeded {
		t.Fatal("result of ambiguous attempt not correlated")
	}
}
