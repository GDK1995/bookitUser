package entites

import "time"

type User struct {
	ID        int    `gorm:"not null"`
	Name      string `gorm:"not null"`
	Surname   string `gorm:"null"`
	Email     string `gorm:"unique;not null"`
	Role      string `gorm:"type:users_role;not null"`
	CreatedAt time.Time
}

type UserClient struct {
	ID     int    `gorm:"primaryKey;autoIncrement"`
	Phone  string `gorm:"null"`
	UserId int    `gorm:"not null"`
}

type UserStaff struct {
	ID          int    `json:"id" gorm:"primaryKey;autoIncrement"`
	JobPosition string `json:"job_position" gorm:"type:job_position;not null"`
	HotelId     int    `json:"hotel_id" gorm:"not null"`
	UserId      int    `json:"user_id" gorm:"not null"`
}
