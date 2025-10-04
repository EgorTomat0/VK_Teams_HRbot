package user

import (
	"VK_Teams_HRbot/internal/models"
)

type UServiceInterface interface {
	CreateUser(userId string, role models.Role, departmentId int) (int, error)
	GetUserByUserId(userId string) (*models.User, error)
}
