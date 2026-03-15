package scanner

import "time"

type Event struct {
	Description string
	UserInput   string
	DateAt      time.Time
}

func NewEvent(result error, userInput string) Event {
	description := ""
	if result != nil {
		description = result.Error()
	}

	return Event{
		Description: description,
		UserInput:   userInput,
		DateAt:      time.Now(),
	}
}
