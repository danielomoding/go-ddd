package handlers

import (
	"go-ddd/services"
	"net/http"
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler(userService *services.UserService) *UserHandler {

	return &UserHandler{
		userService: userService,
	}
}

func (uh *UserHandler) RegisterUserHandler(w http.ResponseWriter, r *http.Request) {

	uh.userService.RegisterUserService("danielomoding", "dabielomodij")

	// hanldes everything
}
