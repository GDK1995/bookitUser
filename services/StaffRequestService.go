package services

import (
	"bookitUser/entitiesDTO"
	"encoding/json"
	"fmt"

	"github.com/streadway/amqp"
)

type StaffRequestService interface {
	PublishRequest(request entitiesDTO.StaffReqDTO)
}

type staffReqService struct {
	channel    *amqp.Channel
	exchange   string
	routingKey string
}

func NewStaffReqService(ch *amqp.Channel, exchange string, routingKey string) StaffRequestService {
	return &staffReqService{
		channel:    ch,
		exchange:   exchange,
		routingKey: routingKey,
	}
}

func (staffReqService *staffReqService) PublishRequest(request entitiesDTO.StaffReqDTO) {
	body, err := json.Marshal(request)
	if err != nil {
		return
	}

	errTwo := staffReqService.channel.Publish(
		staffReqService.exchange,
		staffReqService.routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
	if errTwo != nil {
		fmt.Println("ошибка публикаций")
	} else {
		fmt.Println("успешно опубликовано")
	}
}
