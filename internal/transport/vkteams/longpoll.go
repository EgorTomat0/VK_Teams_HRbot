package vkteams

import (
	"VK_Teams_HRbot/internal/models"
	"VK_Teams_HRbot/internal/repository/departments"
	"VK_Teams_HRbot/internal/service/onboardingForm"
	"VK_Teams_HRbot/internal/service/user"
	"context"
	"encoding/json"
	"fmt"
	botgolang "github.com/mail-ru-im/bot-golang"
	"log"
	"net/http"
	"time"
)

type LongPollServer struct {
	LastEventId int
}

type Services struct {
	UserService       user.UServiceInterface
	OnboardingService onboardingForm.OnboardingInterface
	DepartmentRepo    departments.DepartmentsInterface
}

func StartLongPolling(bot *botgolang.Bot, ctx context.Context, token string, services *Services) {
	for {
		if err := pollEvents(bot, ctx, token, services); err != nil {
			log.Printf("LongPoll error: %v. try to reset connection", err)
			time.Sleep(5 * time.Second)
		}
	}
}

func pollEvents(bot *botgolang.Bot, ctx context.Context, token string, services *Services) error {
	var lpServer LongPollServer
	lpServer.LastEventId = 0
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
			request, err := http.Get(fmt.Sprintf("https://myteam.mail.ru/bot/v1/events/get?token=%s&lastEventId=%d&pollTime=10", token, lpServer.LastEventId))
			if err != nil {
				request.Body.Close()
				return err
			}
			var lpResponse models.LongPollResponse
			if err = json.NewDecoder(request.Body).Decode(&lpResponse); err != nil {
				log.Println("Can not decode JSON", err)
				return err
			}
			request.Body.Close()
			if len(lpResponse.Events) != 0 {
				lpServer.LastEventId = lpResponse.Events[len(lpResponse.Events)-1].EventID
				HandleEvents(bot, lpResponse.Events, services, lpServer.LastEventId)
			}
		}
	}
}

func WaitForMessage(token string, lastEventId int) []botgolang.Event {
	for {
		request, err := http.Get(fmt.Sprintf("https://myteam.mail.ru/bot/v1/events/get?token=%s&lastEventId=%d&pollTime=10", token, lastEventId))
		if err != nil {
			request.Body.Close()
			return nil
		}
		var lpResponse models.LongPollResponse
		if err = json.NewDecoder(request.Body).Decode(&lpResponse); err != nil {
			log.Println("Can not decode JSON", err)
			return nil
		}
		request.Body.Close()
		if len(lpResponse.Events) != 0 {
			return lpResponse.Events
		}
	}
}
