package main

import (
	"fmt"

	"github.com/1nezox1/calendar_events/calendar"
	"github.com/1nezox1/calendar_events/events"
)

func main() {
	e, err := events.NewEvent("Встреча", "2025/06/12 16:33")
	if err != nil {
		fmt.Println("Ошибка создания события:", err)
		return
	}
	calendar.AddEvent("event1", e)

	e, err = events.NewEvent("Прогулка", "05.03.2026")
	if err != nil {
		fmt.Println("Ошибка создания события:", err)
		return
	}
	calendar.AddEvent("event2", e)

	e, err = events.NewEvent("Зал", "06.03.2026")
	if err != nil {
		fmt.Println("Ошибка создания события:", err)
		return
	}
	calendar.AddEvent("event3", e)

	e, err = events.NewEvent("Не важно что тут", "2026/03/08 18:45")
	if err != nil {
		fmt.Println("Ошибка создания события:", err)
		return
	}
	calendar.AddEvent("event4", e)

	calendar.ShowEvents()

	err = calendar.DeleteEvent("event1")
	if err != nil {
		fmt.Println("Ошибка удаления:", err)
		return
	}

	calendar.ShowEvents()

	err = calendar.EditEvent("event2", "Прогулялся", "2026/03/08 18:45")
	if err != nil {
		fmt.Println("Ошибка редактирования:", err)
		return
	}

	calendar.ShowEvents()
}
