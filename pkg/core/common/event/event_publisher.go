package event

type EventPublisher interface {
	AddEventSubscriber(processor EventSubscriber)
	RemoveEventSubscriber(processor EventSubscriber)
	PublishEvent(event EventContext) error
}
