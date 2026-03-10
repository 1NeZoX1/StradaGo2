package main

import (
	"fmt"

	"github.com/1nezox1/calendar_events/calendar"
)

func main() {
	err := calendar.AddEvent("Встреча", "2025/06/12 16:33")
	if err != nil {
		fmt.Println("Ошибка добавления:", err)
		return
	}
	err = calendar.AddEvent("Прогулка", "05.03.2026")
	if err != nil {
		fmt.Println("Ошибка добавления:", err)
		return
	}

	fmt.Println("=== Все события ===")
	calendar.ShowEvents()

	idToDelete := "f50b0def-717f-45e6-a847-0ba83777f29a"
	err = calendar.DeleteEvent(idToDelete)
	if err != nil {
		fmt.Println("Ошибка удаления:", err)
	}

	idToEdit := "ef8c6773-46cf-45e8-af7c-4b1fa8f8dd8f"
	err = calendar.EditEvent(idToEdit, "Созвон", "2025/06/12 16:50")
	if err != nil {
		fmt.Println("Ошибка редактирования:", err)
	}

	fmt.Println("=== После изменений ===")
	calendar.ShowEvents()
}
