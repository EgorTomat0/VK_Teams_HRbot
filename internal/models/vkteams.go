package models

import botgolang "github.com/mail-ru-im/bot-golang"

type LongPollResponse struct {
	OK     bool              `json:"ok"`
	Events []botgolang.Event `json:"events"`
}

//type Event struct {
//	EventId   string         `json:"eventId"`
//	Type      string         `json:"type"`
//	Payload   MessagePayload `json:"payload"`
//	From      From           `json:"from"`
//	Timestamp string         `json:"timestamp"`
//	Text      string         `json:"text"`
//}
//
//type MessagePayload struct {
//	MsgId string `json:"msgId"`
//	Chat  Chat   `json:"chat"`
//}
//
//type Chat struct {
//	ChatId string `json:"chatId"`
//	Type   string `json:"type"`
//	Title  string `json:"title"`
//}
//
//type From struct {
//	UserId    string `json:"userId"`
//	FirstName string `json:"firstName"`
//	LastName  string `json:"lastName"`
//}
