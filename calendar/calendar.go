package calendar

import (
	"errors"
	"fmt"

	"github.com/1nezox1/calendar_events/events" // импортируем пакет с Событиями
)

var eventsMap = make(map[string]events.Event) // мапа событий

func AddEvent(key string, e events.Event) { // принимаем события в аргументе
	eventsMap[key] = e                         // добавляем события по ключу
	fmt.Println("Событие добавлено:", e.Title) // выводим лог для проверки
}

func ShowEvents() {
	for k, v := range eventsMap {
		fmt.Println("Ключ:", k, "- Событие:", v.Title, "- Время:", v.StartAt)
	}
	return
}

func DeleteEvent(key string) error {
	_, ok := eventsMap[key]
	if ok {
		delete(eventsMap, key)
		fmt.Println("Событие по ключу:", key, "удалено")
		return nil
	}
	return errors.New("ключ не найден")
}

func EditEvent(key, title, dateStr string) error {
	_, ok := eventsMap[key]
	if ok {
		newE, err := events.NewEvent(title, dateStr)
		if err != nil {
			return err
		}
		eventsMap[key] = newE
		fmt.Println("Редактирование события по ключу:", key, "прошло успешно")
		return nil
	}
	return errors.New("ключ не найден")
}
