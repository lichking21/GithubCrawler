package broker

import (
	"fmt"

	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMqClient struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

func NewRabbitMqClient(url string) (*RabbitMqClient, error) {
	rconn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("Failed to connect to RabbitMq: [%q]", err)
	}

	ch, err := rconn.Channel()
	if err != nil {
		return nil, fmt.Errorf("Failed to open channel: [%q]", err)
	}

	_, err = ch.QueueDeclare(
		"repos_queue",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("Failed to declare queue: [%q]", err)
	}

	_, err = ch.QueueDeclare(
		"repos_failed", true, false, false, false, nil,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to declare failed queue: %w", err)
	}

	return &RabbitMqClient{rconn, ch}, nil
}
