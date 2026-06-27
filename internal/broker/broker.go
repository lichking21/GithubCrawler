package broker

import (
	"context"
	"encoding/json"

	"github.com/rabbitmq/amqp091-go"
	amqp "github.com/rabbitmq/amqp091-go"
)

type RepoTask struct {
	URL   string `json:"url"`
	Owner string `json:"owner"`
	Name  string `json:"name"`
}

func (rc *RabbitMqClient) PublishTask(ctx context.Context, task RepoTask) error {
	payload, err := json.Marshal(task)
	if err != nil {
		return err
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

func (rc *RabbitMqClient) ConsumeTask(ctx context.Context) (<-chan amqp091.Delivery, error) {
	return rc.channel.ConsumeWithContext(
		ctx,
		"repos_queue",
		"",
		false,
		false,
		false,
		false,
		nil,
	)
}

func (rc *RabbitMqClient) NewChannel() (*amqp.Channel, error) {
	return rc.conn.Channel()
}

func (rc *RabbitMqClient) CloseConection() {
	rc.channel.Close()
	rc.conn.Close()
}
