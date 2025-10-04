package main

import (
	"VK_Teams_HRbot/internal/config"
	"VK_Teams_HRbot/internal/repository/departments"
	"VK_Teams_HRbot/internal/repository/onboardingForm"
	uRepo "VK_Teams_HRbot/internal/repository/user"
	onboardingForm2 "VK_Teams_HRbot/internal/service/onboardingForm"
	"VK_Teams_HRbot/internal/service/user"
	"VK_Teams_HRbot/internal/transport/vkteams"
	"context"
	"github.com/caarlos0/env/v11"
	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
	botgolang "github.com/mail-ru-im/bot-golang"
	"log"
)

func main() {
	_ = godotenv.Load(".env")
	var cfg config.Config
	err := env.Parse(&cfg)
	if err != nil {
		log.Fatal(err)
	}
	bot, err := botgolang.NewBot(cfg.BotToken)
	if err != nil {
		log.Fatal("wrong token")
	}
	ctx, cancel := context.WithCancel(context.Background())
	db, err := pgx.Connect(ctx, cfg.DBUrl)
	if err != nil {
		log.Fatal(err)
	}
	userRepo := uRepo.NewUserRepo(db)
	userService := user.NewUserService(userRepo)
	onboardingRepo := onboardingForm.NewOnboardingFormRepo(userRepo, db)
	onboardingService := onboardingForm2.NewOnboardingService(onboardingRepo)
	departmentRepo := departments.NewDepartmentRepo(db)
	services := vkteams.Services{
		UserService:       userService,
		OnboardingService: onboardingService,
		DepartmentRepo:    departmentRepo,
	}
	defer db.Close(context.Background())
	defer cancel()

	go vkteams.StartLongPolling(bot, ctx, cfg.BotToken, &services)

	<-ctx.Done()
}
