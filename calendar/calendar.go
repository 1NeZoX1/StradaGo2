package calendar

import (
	"errors"
	"fmt"

	"github.com/1nezox1/calendar_events/events" // импортируем пакет с Событиями
)

var calendarEvents = make(map[string]events.Event) // мапа событий

func AddEvent(title string, dateStr string) (events.Event, error) { // принимаем события в аргументе
	e, err := events.NewEvent(title, dateStr)
	if err != nil {
		return events.Event{}, errors.New("ошибка создания события")
	}
	calendarEvents[e.ID] = e // добавляем события по ключу
	fmt.Println("Событие:", e.Title, "добавлено")
	return e, nil // выводим лог для проверки
}

func ShowEvents() {
	for k, v := range calendarEvents {
		fmt.Println("Ключ:", k, "- Событие:", v.Title, "- Время:", v.StartAt)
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
	_, ok := calendarEvents[id]
	if ok {
		newE, err := events.NewEvent(title, dateStr)
		if err != nil {
			return err
		}
		calendarEvents[id] = newE
		return nil
	}
	return errors.New("ключ не найден")
}
