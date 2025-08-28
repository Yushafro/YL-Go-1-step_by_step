package football

type Player struct {
	name    string
	goals   int
	misses  int
	assists int
	rating  float64
}

func NewPlayer(name string, goals, misses, assists int) *Player {
	player := &Player{
		name:    name,
		goals:   goals,
		misses:  misses,
		assists: assists,
	}

	player.CalculateRating()
	return player
}
