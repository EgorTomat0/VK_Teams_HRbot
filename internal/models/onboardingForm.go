package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
)

type OnboardingForm struct {
	Id     int
	Survey Survey
}

type Survey map[string]interface{}

func (o *Survey) Value() (driver.Value, error) {
	return json.Marshal(o)
}

func (o *Survey) Scan(value interface{}) error {
	b, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}

	return json.Unmarshal(b, &o)
}
