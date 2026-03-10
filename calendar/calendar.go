package calendar

import (
	"errors"
	"fmt"

	"github.com/1nezox1/calendar_events/events"
)

type Calendar struct {
	calendarEvents map[string]*events.Event
}

func NewCalendar() *Calendar {
	return &Calendar{
		calendarEvents: make(map[string]*events.Event),
	}
}

func (c *Calendar) AddEvent(title, dateStr string) (*events.Event, error) {
	e, err := events.NewEvent(title, dateStr)
	if err != nil {
		return nil, err
	}
	c.calendarEvents[e.ID] = e
	return e, nil
}

func (c *Calendar) ShowEvents() {
	for id, v := range c.calendarEvents {
		fmt.Println("id:", id, "- Событие:", v.Title, "- Время:", v.StartAt)
	}
	return
}

func (c *Calendar) DeleteEvent(id string) error {
	_, ok := c.calendarEvents[id]
	if !ok {
		return errors.New("ключ не найден")
	}
	delete(c.calendarEvents, id)
	return nil
}

func (c *Calendar) EditEvent(id, title, dateStr string) error {
	e, ok := c.calendarEvents[id]
	if !ok {
		return errors.New("событие с таким id не найдено")
	}
	err := e.UpdateEvent(title, dateStr)
	if err != nil {
		return err
	}
	return nil
}
