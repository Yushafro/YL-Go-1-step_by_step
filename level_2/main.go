package main

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

func translateWeekday(weekday string) string {
	switch weekday {
	case "Monday":
		return "Понедельник"
	case "Tuesday":
		return "Вторник"
	case "Wednesday":
		return "Среда"
	case "Thursday":
		return "Четверг"
	case "Friday":
		return "Пятница"
	case "Saturday":
		return "Суббота"
	case "Sunday":
		return "Воскресенье"
	default:
		return "День недели не известен"
	}
}

func currentDayOfTheWeek() string {
	weekday := time.Now().Weekday().String()

	return translateWeekday(weekday)
}

func dayOrNight() string {
	hour := time.Now().Hour()

	if hour >= 10 || hour <= 22 {
		return "День"
	}

	return "Ночь"
}

func nextFriday() int {
	weekday := time.Now().Weekday().String()

	switch weekday {
	case "Monday":
		return 4
	case "Tuesday":
		return 3
	case "Wednesday":
		return 2
	case "Thursday":
		return 1
	case "Friday":
		return 0
	case "Saturday":
		return 5
	case "Sunday":
		return 6
	default:
		return 0
	}
}

func CheckCurrentDayOfTheWeek(answer string) bool {
	weekday := time.Now().Weekday().String()

	if strings.EqualFold(answer, translateWeekday(weekday)) {
		return true
	}

	return false
}

func CheckNowDayOrNight(answer string) (bool, error) {
	correctAnswer := dayOrNight()

	if utf8.RuneCountInString(answer) != 4 {
		return false, errors.New("исправь свой ответ, а лучше ложись поспать")
	}

	if strings.EqualFold(correctAnswer, answer) {
		return true, nil
	}

	return false, nil
}
