package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Функия ввода Int
func inputInt(prompt string) int {
	fmt.Print(prompt)

	var x int
	fmt.Scanln(&x)

	return x
}

// Функция ввода string
func inputStr(prompt string) string {
	fmt.Print(prompt)

	reader := bufio.NewReader(os.Stdin)
	text, _ := reader.ReadString('\n')

	return strings.TrimSpace(text)
}

type Task struct {
	Id        int
	Text      string
	Completed bool
}

// Функция хранения задач
func tasks() []Task {
	return []Task{}
}

// Функция добавления задачи
func addTask(id *int, tasksList *[]Task) {
	*id += 1
	text := inputStr("Введите задачу: ")
	completed := false

	newTask := Task{
		Id:        *id,
		Text:      text,
		Completed: completed,
	}

	*tasksList = append(*tasksList, newTask)
}

// Функция вывода всех задач
func allTask(id *int, tasksList *[]Task) {
	fmt.Println("\n Список всех ваших задач:")
	for _, h := range *tasksList {
		fmt.Printf("%d). %s (%t)\n", h.Id, h.Text, h.Completed)
	}
}

// Функция удаления задачи
func deleteTask(id *int, tasksList *[]Task) {
	fmt.Println("Введите ID задачи которую хотите удалить: ")

	allTask(id, tasksList)

	choiceDelete := inputInt("Ввод: ")
	choiceDelete -= 1

	if choiceDelete < 0 || choiceDelete >= len(*tasksList) {
		fmt.Println("Некорректный выбор")
		return
	}

	*tasksList = append((*tasksList)[:choiceDelete], (*tasksList)[choiceDelete+1:]...)
	fmt.Println("Задача удалена!")
}

func compliteTask(id *int, tasksList *[]Task) {
	fmt.Println("Введите ID задачи которую выполнили: ")

	allTask(id, tasksList)

	choiceDone := inputInt("Ввод: ")
	choiceDone -= 1

	(*tasksList)[choiceDone].Completed = true

}

func main() {
	var id int
	tasksList := tasks()
	for {
		fmt.Println("\nВыберите действие: ")
		fmt.Println("1. - Добавить задачу;\n2. - Список всех задач;\n3. - Удаление задачи;\n4. - Выполненная задача\n5. - Выход из программы.")

		change := inputInt("Ваш выбор: ")

		if change == 1 {
			addTask(&id, &tasksList)
		} else if change == 2 {
			allTask(&id, &tasksList)
		} else if change == 3 {
			deleteTask(&id, &tasksList)
		} else if change == 4 {
			compliteTask(&id, &tasksList)
		} else if change == 5 {
			break
		}
	}
}
