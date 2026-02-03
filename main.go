package main

import (
	"bookitUser/entites"
	"bookitUser/entitiesDTO"
	"bookitUser/handlres"
	"bookitUser/rabbit"
	"bookitUser/repositories"
	"bookitUser/services"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gorilla/mux"
	"github.com/streadway/amqp"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"log"
	"net/http"

	_ "github.com/lib/pq"
)

var gormDB *gorm.DB

func InitDB() {
	connection := "user=postgres password=Postgresql1995! dbname=bookitUser host=user-db port=5432 sslmode=disable"
	var err error

	for i := 1; i <= 15; i++ {
		gormDB, err = gorm.Open(postgres.Open(connection), &gorm.Config{})
		if err == nil {
			fmt.Println("✅ Connected to DB")
			break
		}
		fmt.Printf("⏳ DB not ready, retry %d/15: %v\n", i, err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}

	gormDB.Exec(`
            DO $$
            BEGIN
                IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'job_position') THEN
                    CREATE TYPE job_position AS ENUM ('owner', 'manager', 'reception');
                END IF;
            END$$;
        `)

	gormDB.Exec(`
            DO $$
            BEGIN
                IF NOT EXISTS (SELECT 1 FROM pg_type WHERE typname = 'users_role') THEN
                    CREATE TYPE users_role AS ENUM ('client', 'staff', 'owner', 'admin');
                END IF;
            END$$;
        `)

	errTwo := gormDB.AutoMigrate(&entites.User{}, &entites.UserClient{}, &entites.UserStaff{})
	if errTwo != nil {
		fmt.Println("Failed to auto-migrate: %v", errTwo)
	}
}
func CloseDB() {
	db, err := gormDB.DB()
	if err != nil {
		return
	}

	errTwo := db.Close()
	if errTwo != nil {
		return
	}
}

func failOnError(err error, msg string) {
	if err != nil {
		log.Panicf("%s: %s", msg, err)
	}
}

func main() {
	InitDB()
	defer CloseDB()

	rabbitURL := "amqp://guest:guest@rabbitmq:5672/"
	conn, err := amqp.Dial(rabbitURL)
	failOnError(err, "Failed to connect to RabbitMQ")
	defer conn.Close()

	staffChannel, errSeven := conn.Channel()
	if errSeven != nil {
		return
	}
	defer staffChannel.Close()

	errEight := rabbit.DeclareStaffEvents(staffChannel)
	if errEight != nil {
		return
	}

	var staffReqService services.StaffRequestService
	staffReqServ := services.NewStaffReqService(staffChannel, "staff_exchange", "staff.request")
	staffReqService = staffReqServ

	ch, errTwo := conn.Channel()
	if errTwo != nil {
		log.Fatal("Channel error ", errTwo)
	}
	defer ch.Close()

	_, errFour := ch.QueueDeclare(
		"user_queue",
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
		"user_queue",
		"",
		true,
		false,
		false,
		false,
		nil,
	)

	staffJoinConsumeChannel, errEleven := conn.Channel()
	if errEleven != nil {
		return
	}
	defer staffJoinConsumeChannel.Close()

	joinMsgs, errTwelve := rabbit.DeclareSTaffJoinResp(staffJoinConsumeChannel)
	if errTwelve != nil {
		return
	}

	var userRepository repositories.UserRepository
	userRepo := repositories.NewUserRepository(gormDB)
	userRepository = userRepo

	var userService services.UserService
	userServ := services.NewUserService(userRepository, staffReqService)
	userService = userServ

	var userHandler handlres.UserHandler
	userHandl := handlres.NewUserHandler(userService)
	userHandler = userHandl

	go func() {
		for msg := range msgs {
			var userDTO entitiesDTO.UserDTO
			errNine := json.Unmarshal(msg.Body, &userDTO)
			if errNine != nil {
				log.Println("JSON error:", errNine)
				continue
			}
			errTen := userService.AddUserS(userDTO)
			if errTen != nil {
				msg.Nack(false, true)
				continue
			}
			msg.Ack(false)
		}
	}()

	go func() {
		for joinMsg := range joinMsgs {
			var staffJoinDTO entitiesDTO.StaffJoinDTO
			errSixteen := json.Unmarshal(joinMsg.Body, &staffJoinDTO)
			if errSixteen != nil {
				return
			}
			fmt.Println("staffJoinDTO", staffJoinDTO)
			if staffJoinDTO.RequestStatus == "approved" {
				staff := entites.UserStaff{
					HotelId:     staffJoinDTO.HotelID,
					UserId:      staffJoinDTO.UserID,
					JobPosition: staffJoinDTO.JobPosition,
				}
				fmt.Println("approved", staff)
				errEighteen := userService.AddStaffS(staff)
				if errEighteen != nil {
					joinMsg.Nack(false, true)
					continue
				}
			} else {
				fmt.Println("Sorry, but u are not staff")
			}
			joinMsg.Ack(false)
		}
	}()

	router := mux.NewRouter()
	router.HandleFunc("/add-user", userHandler.AddUserPost).Methods("POST")
	router.HandleFunc("/get-user/{user_id}", userHandler.GetUserByIdGet).Methods("GET")
	router.HandleFunc("/get-staff", userHandler.GetAllStaffGet).Methods("GET")
	router.HandleFunc("/get-staff/{hotel_id}", userHandler.GetStaffByHotelID).Methods("GET")

	server := http.Server{
		Addr:    ":5051",
		Handler: router,
	}

	errFive := server.ListenAndServe()
	if errFive != nil {
		log.Fatal("Server can not start : ", errFive)
	}
}
