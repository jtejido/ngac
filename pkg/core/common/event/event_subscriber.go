package event

type EventSubscriber interface {
	ProcessEvent(eventCtx EventContext)
}

func SubscribeTo(subscriber EventSubscriber, publisher EventPublisher) {
	publisher.AddEventSubscriber(subscriber)
}
