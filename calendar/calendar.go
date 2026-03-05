package calendar

import (
	"fmt"

	"github.com/1nezox1/calendar_events/events" // импортируем пакет с Событиями
)

var EventsMap = make(map[string]events.Event) // мапа событий

func AddEvent(key string, e events.Event) { // принимаем события в аргументе
	EventsMap[key] = e                         // добавляем события по ключу
	fmt.Println("Событие добавлено:", e.Title) // выводим лог для проверки
}
