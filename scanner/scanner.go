package scanner

import (
	"bufio"
	"errors"
	"os"
	"strings"
	"todoapp/todo"
)

type Scanner struct {
	todoList *todo.List
	events   []Event
}

func NewScanner(todoList *todo.List) *Scanner {
	return &Scanner{
		todoList: todoList,
	}
}

func (s *Scanner) Start() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		printPrompt()
		ok := scanner.Scan()
		if !ok {
			return
		}
		inputText := scanner.Text()
		result := s.process(inputText)
		if result != nil {
			if result.Error() == needExit {
				printExit()
				return
			}

			printResult(result)
		}

		event := NewEvent(result, inputText)
		s.events = append(s.events, event)
	}
}

func (s *Scanner) process(inputText string) error {
	field := strings.Fields(inputText)
	if len(field) == 0 {
		return errors.New(emptyInput)
	}

	cmd := field[0]

	if cmd == "exit" {
		return errors.New(needExit)
	}

	if cmd == "add" {
		return s.cmdAdd(field)
	}

	if cmd == "list" {
		return s.cmdList(field)
	}

	if cmd == "delete" {
		return s.cmdDelete(field)
	}

	if cmd == "done" {
		return s.cmdDone(field)
	}

	if cmd == "help" {
		return s.cmdHelp(field)
	}

	if cmd == "event" {
		return s.cmdEvent(field)
	}

	return errors.New(unknownCommand)
}

func (s *Scanner) cmdAdd(field []string) error {
	if len(field) < 3 {
		return errors.New(wrongArgs)
	}
	title := field[1]
	text := ""
	for i := 2; i < len(field); i++ {
		text += field[i]

		if i != len(field)-1 {
			text += " "
		}
	}

	task := todo.NewTask(title, text)
	s.todoList.AddTask(task)

	printAdd(title)
	return nil
}

func (s *Scanner) cmdList(field []string) error {
	if len(field) != 1 {
		return errors.New(wrongArgs)
	}

	tasks := s.todoList.ListTasks()
	printList(tasks)
	return nil
}

func (s *Scanner) cmdDelete(field []string) error {
	if len(field) != 2 {
		return errors.New(wrongArgs)
	}
	task := field[1]
	deleteTaskResult := s.todoList.DeleteTask(task)
	if deleteTaskResult != nil {
		return deleteTaskResult
	}

	printDelete(task)
	return nil
}

func (s *Scanner) cmdDone(field []string) error {
	if len(field) != 2 {
		return errors.New(wrongArgs)
	}
	task := field[1]
	doneTaskResult := s.todoList.DoneTask(task)
	if doneTaskResult != nil {
		return doneTaskResult
	}

	printDone(task)
	return nil
}

func (s *Scanner) cmdHelp(field []string) error {
	if len(field) != 1 {
		return errors.New(wrongArgs)
	}

	printHelp()
	return nil
}

func (s *Scanner) cmdEvent(field []string) error {
	if len(field) != 1 {
		return errors.New(wrongArgs)
	}

	printEvents(s.events)
	return nil
}
