package calendar

import (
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
