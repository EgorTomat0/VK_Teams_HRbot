package onboardingForm

import (
	"VK_Teams_HRbot/internal/models"
	"VK_Teams_HRbot/internal/repository/onboardingForm"
	"context"
	"log"
)

type OnboardingService struct {
	onboardingRepo onboardingForm.OnboardingFormRepo
}

func (o OnboardingService) CreateForm(department string, form models.Survey) (int, error) {
	id, err := o.onboardingRepo.CreateForm(context.Background(), department, form)
	if err != nil {
		log.Println("service: ", err)
		return 0, err
	}
	return id, nil
}

func (o OnboardingService) GetForm(department string) (*models.OnboardingForm, error) {
	form, err := o.onboardingRepo.GetForm(context.Background(), department)
	if err != nil {
		log.Println("service: ", err)
		return nil, err
	}
	return form, nil
}

func NewOnboardingService(onboardingRepo onboardingForm.OnboardingFormRepo) *OnboardingService {
	return &OnboardingService{onboardingRepo: onboardingRepo}
}
