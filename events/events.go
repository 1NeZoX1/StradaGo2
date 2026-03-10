package events

import (
	"errors"
	"regexp"
	"time"

	"github.com/araddon/dateparse"
	"github.com/google/uuid"
)

type Event struct {
	ID      string
	Title   string
	StartAt time.Time
}

func NewEvent(title, dateStr string) (Event, error) {
	e := Event{}
	err := e.UpdateEvent(title, dateStr)
	if err != nil {
		return Event{}, err
	}
	e.ID = getNextID()
	return e, nil
}

func (e *Event) UpdateEvent(title, dateStr string) error {
	t, err := validateAndParse(title, dateStr)
	if err != nil {
		return err
	}
	e.Title = title
	e.StartAt = t
	return nil
}

func isValidTitle(title string) bool {
	pattern := "^[a-zA-Z0-9а-яА-ЯёЁ ,.-]{3,50}$"
	matched, err := regexp.MatchString(pattern, title) // проверка
	if err != nil {
		return false
	}
	return matched
}
func validateAndParse(title, dateStr string) (time.Time, error) {
	n := isValidTitle(title)
	if !n {
		return time.Time{}, errors.New("недопустимые символы")
	}
	t, err := dateparse.ParseAny(dateStr)
	if err != nil {
		return time.Time{}, errors.New("неверный формат даты")
	}
	return t, nil
}

func getNextID() string {
	return uuid.New().String() // создает и возвращает уникальный айди
}
