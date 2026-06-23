package broker

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/rabbitmq/amqp091-go"
	amqp "github.com/rabbitmq/amqp091-go"
)

func (rc *RabbitMqClient) Publisher(ctx context.Context, repoUrl string) error {
	payload, err := json.Marshal(map[string]string{"url": repoUrl})
	if err != nil {
		return fmt.Errorf("Failed to encode to JSON: [%q]", err)
	}

	return rc.channel.PublishWithContext(
		ctx,
		"",
		"repos_queue",
		false,
		false,
		amqp091.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         payload,
		})
}

func (rc *RabbitMqClient) CloseCoonection() {
	rc.channel.Close()
	rc.conn.Close()
}
