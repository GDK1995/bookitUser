package rabbit

import (
	"log"

	"github.com/streadway/amqp"
)

func DeclareSTaffJoinResp(ch *amqp.Channel) (<-chan amqp.Delivery, error) {
	_, errFour := ch.QueueDeclare(
		"staff_join_queue",
		true,
		false,
		false,
		false,
		nil,
	)
	if errFour != nil {
		log.Fatal("Queue declare error", errFour)
	}

	msgs, _ := ch.Consume(
		"staff_join_queue",
		"",
		false,
		false,
		false,
		false,
		nil,
	)

	return msgs, nil
}
