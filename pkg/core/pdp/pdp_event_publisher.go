package pdp

import coreevent "github.com/jtejido/ngac/pkg/core/common/event"

type PDPEventPublisher struct {
	subscribers []coreevent.EventSubscriber
}

func NewPDPEventPublisher(subscribers []coreevent.EventSubscriber) *PDPEventPublisher {
	return &PDPEventPublisher{subscribers: append([]coreevent.EventSubscriber{}, subscribers...)}
}

func (p *PDPEventPublisher) AddEventSubscriber(processor coreevent.EventSubscriber) {
	p.subscribers = append(p.subscribers, processor)
}

func (p *PDPEventPublisher) RemoveEventSubscriber(processor coreevent.EventSubscriber) {
	for i, subscriber := range p.subscribers {
		if subscriber != processor {
			continue
		}
		p.subscribers = append(p.subscribers[:i], p.subscribers[i+1:]...)
		return
	}
}

func (p *PDPEventPublisher) PublishEvent(eventCtx coreevent.EventContext) error {
	for _, subscriber := range p.subscribers {
		subscriber.ProcessEvent(eventCtx)
	}
	return nil
}
