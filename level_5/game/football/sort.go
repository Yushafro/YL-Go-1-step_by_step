package football

import (
	"math"
	"slices"
)

func nameSort(a, b Player) int {
	switch a.name < b.name {
	case true:
		return -1
	case false:
		return 1
	default:
		return 0
	}
}

func GoalsSort(players []Player) []Player {
	slices.SortFunc(players, func(a, b Player) int {
		if a.rating == b.rating {
			return nameSort(a, b)
		}

		return -(a.goals - b.goals)
	})

	return players
}

func RatingSort(players []Player) []Player {
	slices.SortFunc(players, func(a, b Player) int {
		if a.rating == b.rating {
			return nameSort(a, b)
		}

		return -int(math.Ceil(a.rating - b.rating))
	})

	return players
}

func GmSort(players []Player) []Player {
	slices.SortFunc(players, func(a, b Player) int {
		if a.rating == b.rating {
			return nameSort(a, b)
		}

		aRatio := float64(a.goals)
		bRatio := float64(b.goals)

		if a.misses != 0 {
			aRatio /= float64(a.misses)
		}
		if b.misses != 0 {
			bRatio /= float64(b.misses)
		}

		return -int(math.Ceil(aRatio - bRatio))
	})

	return players
}
