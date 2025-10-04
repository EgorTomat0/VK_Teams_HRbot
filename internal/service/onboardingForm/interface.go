package onboardingForm

import "VK_Teams_HRbot/internal/models"

type OnboardingInterface interface {
	CreateForm(department string, form models.Survey) (int, error)
	GetForm(department string) (*models.OnboardingForm, error)
}
