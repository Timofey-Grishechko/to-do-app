package todo

import "errors"

type List struct {
	tasks map[string]Task
}

func NewList() *List {
	return &List{
		tasks: make(map[string]Task),
	}
}

func (l *List) AddTask(task Task) {
	l.tasks[task.Title] = task
}

func (l *List) ListTasks() map[string]Task {
	return l.tasks
}

func (l *List) DoneTask(title string) error {
	task, ok := l.tasks[title]
	if !ok {
		return errors.New(taskNotFound)
	}

	task.Done()
	return nil
}

func (l *List) DeleteTask(title string) error {
	_, ok := l.tasks[title]
	if !ok {
		return errors.New(taskNotFound)
	}

	delete(l.tasks, title)

	return nil
}
