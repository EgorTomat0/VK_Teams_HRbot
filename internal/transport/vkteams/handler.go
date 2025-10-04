package vkteams

import (
	"VK_Teams_HRbot/internal/models"
	"VK_Teams_HRbot/internal/repository/departments"
	onboardingForm "VK_Teams_HRbot/internal/service/onboardingForm"
	"VK_Teams_HRbot/internal/service/user"
	"context"
	"fmt"
	botgolang "github.com/mail-ru-im/bot-golang"
	"log"
	"regexp"
	"slices"
	"strings"
)

func HandleEvents(bot *botgolang.Bot, events []botgolang.Event, services *Services, lei int) {
	for _, event := range events {
		switch event.Type {
		case "newMessage":
			msgPayload := event.Payload
			switch msgPayload.Text {
			case "/start":
				handleNewUser(msgPayload.From.ID, bot, services.UserService, services.DepartmentRepo)
			}
		case "callbackQuery":
			callbackPayload := event.Payload
			deps, _ := services.DepartmentRepo.GetAllDepartments(context.Background())
			var hrDeps []string
			for _, dep := range deps {
				hrDeps = append(hrDeps, fmt.Sprintf("hr_%s", dep))
			}
			switch {
			case callbackPayload.CallbackData == "new_survey":
				deps, _ := services.DepartmentRepo.GetAllDepartments(context.Background())
				var buttons [][]botgolang.Button
				for _, dep := range deps {
					buttons = append(buttons, []botgolang.Button{{
						Text:         dep,
						CallbackData: fmt.Sprintf("hr_%s", dep),
						Style:        "primary",
					}})
				}
				depKeyboard := botgolang.Keyboard{Rows: buttons}
				msg := bot.NewInlineKeyboardMessage(callbackPayload.From.ID, "Для какого отдела эта анкета?", depKeyboard)
				msg.Send()
			case slices.Contains(hrDeps, callbackPayload.CallbackData):
				fmt.Println(callbackPayload.CallbackData[3:])
				handleNewOnboardingForm(callbackPayload.From.ID, bot, services.OnboardingService, lei, callbackPayload.CallbackData[3:])
			case slices.Contains(deps, callbackPayload.CallbackData):
				depId, _ := services.DepartmentRepo.GetIdByName(context.Background(), callbackPayload.CallbackData)
				_, err := services.UserService.CreateUser(callbackPayload.From.ID, "employee", depId)
				if err != nil {
					log.Println(err)
				}
				handleOnboarding(callbackPayload.From.ID, bot, services.OnboardingService, lei, callbackPayload.CallbackData)
			}
		default:
			log.Println("Unknown event:", event.Type)
		}
	}
}

func handleNewUser(userId string, bot *botgolang.Bot, userService user.UServiceInterface, departmentsRepo departments.DepartmentsInterface) {
	u, err := userService.GetUserByUserId(userId)
	if err != nil {
		log.Println("lalalal", err)
		return
	}
	if u.Role == "hr" || u.Role == "owner" {
		buttons := [][]botgolang.Button{
			{botgolang.Button{
				Text:         "Создать анкету для новичков",
				CallbackData: "new_survey",
				Style:        "primary",
			}},
			{botgolang.Button{
				Text:         "Добавить нового hr",
				CallbackData: "new_survey",
				Style:        "primary",
			}},
		}
		welcomeAdminKeyboard := botgolang.Keyboard{Rows: buttons}
		msg := bot.NewInlineKeyboardMessage(userId, "Привет, я HR-бот, готов помочь тебе исполнять твои тривиальные задачи! :)", welcomeAdminKeyboard)
		msg.Send()
	} else {
		fmt.Println("xxx")
		deps, _ := departmentsRepo.GetAllDepartments(context.Background())
		fmt.Println(deps)
		var buttons [][]botgolang.Button
		for _, dep := range deps {
			buttons = append(buttons, []botgolang.Button{{
				Text:         dep,
				CallbackData: dep,
				Style:        "primary",
			}})
		}
		welcomeKeyboard := botgolang.Keyboard{Rows: buttons}
		msg := bot.NewInlineKeyboardMessage(userId, "Привет, я HR-бот, помогу тебе освоитья на новом месте! :)\nВ каком отделе ты работаешь?", welcomeKeyboard)
		msg.Send()
	}
}

func handleNewOnboardingForm(userId string, bot *botgolang.Bot, onboardingService onboardingForm.OnboardingInterface, lei int, department string) {
	msg := bot.NewTextMessage(userId, "Пришли мне вопросы следующим сообщением в формате: *Вопрос*? *Варианты ответа если необходимы*\nРазделяя вопросы переходом на следующую строку")
	msg.Send()
	resp := WaitForMessage("001.3459417675.1941059977:1011826403", lei+1)
	for _, receivedMsg := range resp {
		receivedMsgPayload := receivedMsg.Payload
		matched, _ := regexp.MatchString("(.+\\?\\s?(.+/.+)*\\n)+(.+\\?\\s?(.+/.+)*$)", receivedMsgPayload.Text)
		if matched {
			questions := strings.Split(receivedMsgPayload.Text, "\n")
			survey := make(models.Survey)
			for _, question := range questions {
				q := strings.Split(question, "? ")
				fmt.Println(q, len(q))
				if len(q) > 1 {
					survey[fmt.Sprintf("%s?", q[0])] = q[1]
				} else {
					survey[q[0]] = ""
				}
			}
			_, err := onboardingService.CreateForm(department, survey)
			if err != nil {
				log.Println(err)
			}
			msg = bot.NewTextMessage(userId, "Анкета для новичков успешно создана!")
			msg.Send()
		} else {
			msg = bot.NewTextMessage(userId, "Неверный формат сообщения.")
			msg.Send()
		}
	}
}

func handleOnboarding(userId string, bot *botgolang.Bot, onboardingService onboardingForm.OnboardingInterface, lei int, department string) {
	msg := bot.NewTextMessage(userId, "Пожалуйста, пройдите опрос, чтобы мы с вами могли лучше познакомиться")
	msg.Send()
	form, _ := onboardingService.GetForm(department)
	fmt.Println(form)
	survey := form.Survey
	for k, v := range survey {
		if v == "" {
			msg = bot.NewTextMessage(userId, k)
			msg.Send()
			WaitForMessage("001.3459417675.1941059977:1011826403", lei+1)
			lei += 1
		} else {
			var buttons [][]botgolang.Button
			for _, option := range strings.Split(v.(string), "/") {
				buttons = append(buttons, []botgolang.Button{{
					Text:         option,
					CallbackData: option,
					Style:        "primary",
				}})
			}
			optionsKeyboard := botgolang.Keyboard{Rows: buttons}
			msg = bot.NewInlineKeyboardMessage(userId, k, optionsKeyboard)
			msg.Send()
			WaitForMessage("001.3459417675.1941059977:1011826403", lei+1)
			lei += 1
		}

	}
	msg = bot.NewTextMessage(userId, "Спасибо за прохождение опроса! Ответы записаны.")
	msg.Send()
}
