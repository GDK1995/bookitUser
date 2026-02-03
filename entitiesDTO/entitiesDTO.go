package entitiesDTO

type UserDTO struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Surname  string `json:"surname"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Role     string `json:"role"`
	Position string `json:"position"`
	HotelId  int    `json:"hotel_id"`
}

type StaffReqDTO struct {
	HotelID     int    `json:"hotel_id"`
	UserID      int    `json:"user_id"`
	Name        string `json:"name"`
	Surname     string `json:"surname"`
	JobPosition string `json:"job_position"`
}

type StaffJoinDTO struct {
	HotelID       int    `json:"hotel_id"`
	UserID        int    `json:"user_id"`
	JobPosition   string `json:"job_position"`
	RequestStatus string `json:"request_status"`
}
