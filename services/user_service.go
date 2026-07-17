package services

import (
	"send_email_go_rest/models"
	"send_email_go_rest/repositories"
)

type UserService interface {
	RegisterUser(req *models.RegisterUserRequest) (resp *models.RegisterUserResponse, err error)
	FindUserByEmail(email string) (user *models.User, err error)
}

type userService struct {
	userRepo repositories.UserRepository
}

func NewUserService(userRepo repositories.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (us *userService) RegisterUser(req *models.RegisterUserRequest) (resp *models.RegisterUserResponse, err error) {

	resp, err = us.userRepo.RegisterUser(req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (us *userService) FindUserByEmail(email string) (user *models.User, err error) {
	return us.userRepo.FindUserByEmail(email)
}
