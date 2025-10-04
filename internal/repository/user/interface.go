package user

import (
	"VK_Teams_HRbot/internal/models"
	"context"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user models.User) (int, error)
	GetUserByUserId(ctx context.Context, userId string) (*models.User, error)
}
