package onboardingForm

import (
	"VK_Teams_HRbot/internal/models"
	"context"
)

type OnboardingForm interface {
	CreateForm(ctx context.Context, department string, form models.Survey) (int, error)
	GetForm(ctx context.Context, department string) (*models.OnboardingForm, error)
}
