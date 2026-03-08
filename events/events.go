package events

import (
	"errors"
	"regexp"
	"time"

	"github.com/araddon/dateparse"
)

type Event struct {
	Title   string
	StartAt time.Time
}

func NewEvent(title, dateStr string) (Event, error) {
	n := isValidTitle(title)
	if !n {
		return Event{}, errors.New("недопустимые символы")
	}
	t, err := dateparse.ParseAny(dateStr)
	if err != nil {
		return Event{}, errors.New("неверный формат даты")
	}
	return Event{
		Title:   title,
		StartAt: t,
	}, nil
}

func isValidTitle(title string) bool {
	pattern := "^[a-zA-Z0-9а-яА-ЯёЁ ,.-]{3,50}$"
	matched, err := regexp.MatchString(pattern, title) // проверка
	if err != nil {
		return false
	}
	return matched
}
