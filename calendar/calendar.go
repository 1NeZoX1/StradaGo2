package calendar

import (
	"errors"
	"fmt"

	"github.com/1nezox1/calendar_events/events" // импортируем пакет с Событиями
)

var calendarEvents = make(map[string]events.Event) // мапа событий

func AddEvent(title, dateStr string) error { // принимаем события в аргументе
	e, err := events.NewEvent(title, dateStr)
	if err != nil {
		return err
	}
	calendarEvents[e.ID] = e
	return nil
}

func ShowEvents() {
	for k, v := range calendarEvents {
		fmt.Println("id:", k, "- Событие:", v.Title, "- Время:", v.StartAt)
	}
	return
}

func DeleteEvent(id string) error {
	_, ok := calendarEvents[id]
	if ok {
		delete(calendarEvents, id)
		return nil
	}
	return errors.New("ключ не найден")
}

func EditEvent(id, title, dateStr string) error {
	e, exists := calendarEvents[id]
	if !exists {
		return errors.New("событие с таким id не найдено")
	}
	err := e.UpdateEvent(title, dateStr)
	if err != nil {
		return err
	}
	calendarEvents[id] = e
	return nil
}
