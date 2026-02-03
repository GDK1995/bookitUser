package rabbit

import (
	"github.com/streadway/amqp"
)

func DeclareStaffEvents(ch *amqp.Channel) error {
	errThree := ch.ExchangeDeclare(
		"staff_exchange",
		"direct",
		true,
		false,
		false,
		false,
		nil,
	)
	if errThree != nil {
		return errThree
	}

	q, errFour := ch.QueueDeclare(
		"staff_queue",
		true,
		false,
		false,
		false,
		nil,
	)
	if errFour != nil {
		return errFour
	}

	errFive := ch.QueueBind(
		q.Name,
		"staff.request",
		"staff_exchange",
		false,
		nil,
	)
	if errFive != nil {
		return errFive
	}

	return nil
}
