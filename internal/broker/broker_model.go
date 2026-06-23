package broker

import (
	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMqClient struct {
	conn *amqp.Connection
}
