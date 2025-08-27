package main

import (
	"fmt"
)

func main() {
	const places = 5
	var students [5]string
	var queue int

	for {
		var str string
		var number int

		n, _ := fmt.Scanln(&str, &number)

		switch n {
		case 1:
			command := str

			switch command {
			case "очередь":
				printQueue(students)
			case "количество":
				fmt.Printf("Осталось свободных мест: %d\n", places-queue)
				fmt.Printf("Всего человек в очереди: %d\n", queue)
			case "конец":
				printQueue(students)
				return
			default:
				fmt.Println("некорректный ввод")
			}
		case 2:
			if number < 1 || number > places {
				printError(number, "некорректный ввод")

				continue
			} else if queue == places {
				printError(number, "очередь переполнена")

				continue
			} else if students[number-1] != "" {
				printError(number, "место уже занято")

				continue
			}

			students[number-1] = str
			queue++
		}
	}
}

func printQueue(students [5]string) {
	for i, student := range students {
		if student == "" {
			fmt.Printf("%d. -\n", i+1)

			continue
		}

		fmt.Printf("%d. %s\n", i+1, student)
	}
}

func printError(place int, reason string) {
	fmt.Printf("Запись на место номер %d невозможна: %s\n", place, reason)
}
