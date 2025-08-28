package football

func (p *Player) CalculateRating() {
	p.rating = (float64(p.goals) + float64(p.assists)/2)

	if p.misses != 0 {
		p.rating /= float64(p.misses)
	}
}
