package main

import (
	"fmt"

	"github.com/yushafro/YL-Go-step_by_step/level_5/game/football"
)

func main() {
	players := []football.Player{
		*football.NewPlayer("Арсений", 5, 2, 0),
		*football.NewPlayer("Михаил", 0, 1, 4),
		*football.NewPlayer("Андрей", 5, 2, 0),
		*football.NewPlayer("Илья", 3, 0, 1),
		*football.NewPlayer("Дмитрий", 1, 4, 0),
	}

	fmt.Println("Goal sort:\n", football.GoalsSort(players))
	fmt.Println("Rating sort:\n", football.RatingSort(players))
	fmt.Println("G/M sort:\n", football.GmSort(players))
}
