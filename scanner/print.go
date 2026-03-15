package scanner

import (
	"fmt"
	"todoapp/todo"

	"github.com/k0kubun/pp"
)

func printResult(result error) {
	fmt.Println("Результат выполнения команды:", result)
	fmt.Println("")
}

func printPrompt() {
	fmt.Print("Введите команду: ")
}

func printExit() {
	fmt.Print("Завершение работы .... До скорого!")
}

func printAdd(title string) {
	fmt.Println("Задача '" + title + "' успешно добавлена")
	fmt.Println("")
}

func printList(list map[string]todo.Task) {
	pp.Println("Список дел: ", list)
	fmt.Println("")
}

func printDelete(title string) {
	fmt.Println("Задача '" + title + "' успешно удалена")
	fmt.Println("")
}

func printDone(title string) {
	fmt.Println("Поздравляю! Задача '" + title + "' успешно выполнена! Вы молодец!")
	fmt.Println("")
}

func printEvents(events []Event) {
	pp.Println("Список событий: ", events)
	fmt.Println("")
}

func printHelp() {
	fmt.Println("add {задача} {описание} - добавляет задачу")
	fmt.Println("list - выводит список задач")
	fmt.Println("delete {задача} - удаляет запись")
	fmt.Println("done {задача} - помечается задачу как выполненную")
	fmt.Println("event - выводит список всех событий")
	fmt.Println("help - выводит список команд")
	fmt.Println("exit - завершает работу программы")
	fmt.Println("")

}
