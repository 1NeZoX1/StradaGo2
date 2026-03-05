package main

import (
	"fmt"
	"time"

	"github.com/1nezox1/calendar_events/calendar"
	"github.com/1nezox1/calendar_events/events"
)

func main() {
	e := events.Event{ // создаем событие типа Event
		Title:   "Прогуляться по пути в зал",
		StartAt: time.Now(), // простая работа с датой :)
	}
	calendar.AddEvent("прогулка", e)  // добавляем событие в календарь
	fmt.Println("Календарь обновлён") // сообщаем о результате
	fmt.Println(calendar.EventsMap)
}
