package modification_test

import coreevent "github.com/jtejido/ngac/pkg/core/common/event"

type testEventSubscriber struct {
	eventContext coreevent.EventContext
}

func (s *testEventSubscriber) EventContext() coreevent.EventContext {
	return s.eventContext
}

func (s *testEventSubscriber) ProcessEvent(eventCtx coreevent.EventContext) {
	s.eventContext = eventCtx
}
