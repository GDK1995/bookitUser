package repositories

import (
	"bookitUser/entites"
	"fmt"

	"gorm.io/gorm"
)

type UserRepository interface {
	AddUser(user entites.User) error
	AddClient(client entites.UserClient) error
	AddStaff(staff entites.UserStaff) error
	GetAllStaff() []entites.UserStaff
	GetUserByHotelId(hotelId int) []entites.UserStaff
	GetUserById(userId int) entites.User
}

type userRepository struct {
	gormDB *gorm.DB
}

func NewUserRepository(gormDB *gorm.DB) UserRepository {
	return &userRepository{gormDB: gormDB}
}

func (userRepository *userRepository) AddUser(user entites.User) error {
	err := userRepository.gormDB.Create(&user).Error
	if err != nil {
		return err
	}

	return nil
}

func (userRepository *userRepository) AddClient(client entites.UserClient) error {
	err := userRepository.gormDB.Create(&client).Error
	if err != nil {
		return err
	}

	return nil
}

func (userRepository *userRepository) AddStaff(staff entites.UserStaff) error {
	fmt.Println("staff repo", staff)
	err := userRepository.gormDB.Create(&staff).Error
	if err != nil {
		return err
	}

	return nil
}

func (userRepository *userRepository) GetAllStaff() []entites.UserStaff {
	var staffs []entites.UserStaff
	userRepository.gormDB.Find(&staffs)
	return staffs
}

func (userRepository *userRepository) GetUserByHotelId(hotelId int) []entites.UserStaff {
	var staffList []entites.UserStaff
	userRepository.gormDB.Where("hotel_id  = ?", hotelId).Find(&staffList)
	return staffList
}

func (userRepository *userRepository) GetUserById(userId int) entites.User {
	var user entites.User
	userRepository.gormDB.First(&user, userId)
	return user
}
