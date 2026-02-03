package handlres

import (
	"bookitUser/entitiesDTO"
	"bookitUser/services"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type UserHandler interface {
	AddUserPost(w http.ResponseWriter, r *http.Request)
	GetAllStaffGet(w http.ResponseWriter, r *http.Request)
	GetStaffByHotelID(w http.ResponseWriter, r *http.Request)
	GetUserByIdGet(w http.ResponseWriter, r *http.Request)
}

type userHandler struct {
	userService services.UserService
}

func NewUserHandler(userService services.UserService) UserHandler {
	return &userHandler{userService: userService}
}

func (userHandler *userHandler) AddUserPost(w http.ResponseWriter, r *http.Request) {
	var userDTO entitiesDTO.UserDTO
	err := json.NewDecoder(r.Body).Decode(&userDTO)
	if err != nil {
		return
	}

	userHandler.userService.AddUserS(userDTO)
}

func (userHandler *userHandler) GetAllStaffGet(w http.ResponseWriter, r *http.Request) {
	err := json.NewEncoder(w).Encode(userHandler.userService.GetAllStaffS())
	if err != nil {
		return
	}
}

func (userHandler *userHandler) GetStaffByHotelID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	strHotelId := vars["hotel_id"]

	hotelId, err := strconv.Atoi(strHotelId)
	if err != nil {
		http.Error(w, "invalid hotel id", http.StatusBadRequest)
		return
	}

	errTwo := json.NewEncoder(w).Encode(userHandler.userService.GetUserByHotelIdS(hotelId))
	if errTwo != nil {
		return
	}
}

func (userHandler *userHandler) GetUserByIdGet(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	strHotelId := vars["user_id"]

	id, err := strconv.Atoi(strHotelId)
	if err != nil {
		http.Error(w, "invalid user id", http.StatusBadRequest)
		return
	}

	errTwo := json.NewEncoder(w).Encode(userHandler.userService.GetUserByIdS(id))
	if errTwo != nil {
		return
	}
}
