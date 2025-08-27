package main

import (
	"fmt"
	"math"
	"time"
)

func main() {
	var t, name, surname, patronymic string
	var summary1, summary2, summary3 float64

	fmt.Scanln(&t)
	fmt.Scanln(&name)
	fmt.Scanln(&surname)
	fmt.Scanln(&patronymic)
	fmt.Scanln(&summary1)
	fmt.Scanln(&summary2)
	fmt.Scanln(&summary3)

	startTime, _ := time.Parse("02.01.2006", t)
	dateSignedContract := time.Date(startTime.Year(), startTime.Month(), startTime.Day()+15, 0, 0, 0, 0, time.Local).Format("02.01.2006")

	rubleSummary := summary1 + summary2 + summary3
	pennySummary := math.Round((rubleSummary - math.Floor(rubleSummary)) * 100)

	fmt.Printf("Уважаемый, %s %s %s, доводим до вашего сведения, что бухгалтерия сформировала документы по факту выполненной вами работы.\nДата подписания договора: %s. Просим вас подойти в офис в любое удобное для вас время в этот день.\nОбщая сумма выплат составит %.0f руб. %.0f коп.\n\nС уважением,\nГл. бух. Иванов А.Е.", surname, name, patronymic, dateSignedContract, math.Floor(rubleSummary), pennySummary)
}
