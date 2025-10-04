package user

import (
	"VK_Teams_HRbot/internal/models"
	"VK_Teams_HRbot/internal/repository/user"
	"context"
	"log"
)

type UserService struct {
	userRepo user.UserRepository
}

func (u *UserService) GetUserByUserId(userId string) (*models.User, error) {
	us, err := u.userRepo.GetUserByUserId(context.Background(), userId)
	if err != nil {
		log.Println(err, "service")
		return nil, err
	}
	return us, nil
}

func (u *UserService) CreateUser(userId string, role models.Role, departmentId int) (int, error) {
	id, err := u.userRepo.CreateUser(context.Background(), models.User{UserId: userId, Role: role, DepartmentId: departmentId})
	if err != nil {
		log.Println("service: ", err)
		return 0, err
	}
	return id, nil
}

func NewUserService(userRepo user.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}
