package main

import (
	"fmt"

	"github.com/1nezox1/calendar_events/calendar"
)

func main() {
	event1, err1 := calendar.AddEvent("Встреча", "2025/06/12 16:33")
	if err1 != nil {
		fmt.Println("Ошибка:", err1)
		return
	}

	event2, err2 := calendar.AddEvent("Еще одна встреча", "2025/06/12 15:00")
	if err2 != nil {
		fmt.Println("Ошибка:", err2)
		return
	}

	calendar.ShowEvents()

	err := calendar.DeleteEvent(event1.ID)
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	fmt.Println("Событие удалено")

	err = calendar.EditEvent(event2.ID, "Созвон", "2025/06/12 16:50")
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	fmt.Println("Событие изменено")

	calendar.ShowEvents()
}
