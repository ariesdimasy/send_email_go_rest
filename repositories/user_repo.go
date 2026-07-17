package repositories

import (
	"send_email_go_rest/models"

	"gorm.io/gorm"
)

type UserRepository interface {
	RegisterUser(req *models.RegisterUserRequest) (resp *models.RegisterUserResponse, err error)
	FindUserByEmail(email string) (user *models.User, err error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (ur *userRepository) RegisterUser(req *models.RegisterUserRequest) (resp *models.RegisterUserResponse, err error) {
	user := &models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}

	if err := ur.db.Create(user).Error; err != nil {
		return nil, err
	}

	resp = &models.RegisterUserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}

	return resp, nil
}

func (ur *userRepository) FindUserByEmail(email string) (user *models.User, err error) {
	user = &models.User{}

	if err := ur.db.Where("email = ? ", email).First(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}
