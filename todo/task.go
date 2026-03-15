package todo

import "time"

type Task struct {
	Title  string
	Text   string
	IsDone bool

	CreationTime time.Time
	DoneAt       *time.Time
}

func NewTask(title string, text string) Task {
	return Task{
		Title:  title,
		Text:   text,
		IsDone: false,

		CreationTime: time.Now(),
		DoneAt:       nil,
	}
}

func (task *Task) Done() {
	task.IsDone = true
	now := time.Now()
	task.DoneAt = &now
}
