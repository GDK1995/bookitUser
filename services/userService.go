package services

import (
	"bookitUser/entites"
	"bookitUser/entitiesDTO"
	"bookitUser/repositories"
	"fmt"
)

type UserService interface {
	AddUserS(userDTO entitiesDTO.UserDTO) error
	AddStaffS(staff entites.UserStaff) error
	GetAllStaffS() []entites.UserStaff
	GetUserByHotelIdS(hotelId int) []entites.UserStaff
	GetUserByIdS(userId int) entites.User
}

type userService struct {
	userRepository  repositories.UserRepository
	staffReqService StaffRequestService
}

func NewUserService(userRepository repositories.UserRepository, staffReqService StaffRequestService) UserService {
	return &userService{userRepository: userRepository, staffReqService: staffReqService}
}

func (userService *userService) AddUserS(userDTO entitiesDTO.UserDTO) error {
	var user entites.User
	user.ID = userDTO.ID
	user.Name = userDTO.Name
	user.Surname = userDTO.Surname
	user.Email = userDTO.Email
	user.Role = userDTO.Role

	err := userService.userRepository.AddUser(user)
	if err != nil {
		return err
	}

	if userDTO.Role == "client" {
		client := entites.UserClient{
			Phone:  userDTO.Phone,
			UserId: userDTO.ID,
		}

		errTwo := userService.userRepository.AddClient(client)
		if errTwo != nil {
			return errTwo
		}
	} else if userDTO.Role == "staff" {
		staff := entitiesDTO.StaffReqDTO{
			JobPosition: userDTO.Position,
			HotelID:     userDTO.HotelId,
			UserID:      userDTO.ID,
			Name:        userDTO.Name,
			Surname:     userDTO.Surname,
		}

		userService.staffReqService.PublishRequest(staff)
	} else if userDTO.Role == "owner" {
		owner := entites.UserStaff{
			JobPosition: userDTO.Position,
			HotelId:     userDTO.HotelId,
			UserId:      userDTO.ID,
		}

		errTwo := userService.AddStaffS(owner)
		if errTwo != nil {
			return errTwo
		}
	}

	return nil
}

func (userService *userService) AddStaffS(staff entites.UserStaff) error {
	fmt.Println("staff service", staff)
	Seventeen := userService.userRepository.AddStaff(staff)
	if Seventeen != nil {
		return Seventeen
	}

	return nil
}

func (userService *userService) GetAllStaffS() []entites.UserStaff {
	staffs := userService.userRepository.GetAllStaff()
	return staffs
}

func (userService *userService) GetUserByHotelIdS(hotelId int) []entites.UserStaff {
	return userService.userRepository.GetUserByHotelId(hotelId)
}

func (userService *userService) GetUserByIdS(userId int) entites.User {
	return userService.userRepository.GetUserById(userId)
}
