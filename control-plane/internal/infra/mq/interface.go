package mq

type Message struct {
	Payload string
	Headers map[string]string
}

type IQueue interface {
	// Declare a queue
	DeclareQueue(name string) error

	// Delete a queue
	DeleteQueue(name string) error

	// Publish a message
	Publish(queue string, msg *Message) error

	// Close queue connection
	Close() error
}
