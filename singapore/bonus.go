package singapore

import "slices"

type combination struct {
	name  string
	tiles []int
	units int
	tai   int
}

func combinations(i int, s Settings) []combination {
	var out []combination
	if s.Flowers {
		out = append(out,
			combination{"Seat flowers", []int{34 + i, 38 + i}, 1, 0},
			combination{"All seasons", []int{34, 35, 36, 37}, 2, 1},
			combination{"All plants", []int{38, 39, 40, 41}, 2, 1})
	}
	if s.Animals {
		out = append(out,
			combination{"Cat and rat", []int{42, 43}, 1, 0},
			combination{"Rooster and centipede", []int{44, 45}, 1, 0},
			combination{"All animals", []int{42, 43, 44, 45}, 2, 0})
	}
	return out
}
func (c combination) complete(tiles []int) bool {
	for _, x := range c.tiles {
		if !slices.Contains(tiles, x) {
			return false
		}
	}
	return true
}

func (g *Game) flowers(i int) int {
	n := 0
	for _, x := range g.Seats[i].Bonus {
		if x < 42 {
			n++
		}
	}
	return n
}

func (g *Game) expose(i, x int, original bool) {
	seat := &g.Seats[i]
	seat.Bonus = append(seat.Bonus, x)
	for _, c := range combinations(i, g.Settings) {
		// Each bonus tile is unique. Only combinations containing this
		// tile can have just become complete.
		if !slices.Contains(c.tiles, x) || !c.complete(seat.Bonus) {
			continue
		}
		if original {
			c.units *= 2
			c.name += " · original deal"
		}
		g.instant(-1, i, c.units, c.name)
	}
}

func (w *Winner) bonus(tiles []int, s Settings) {
	for _, x := range tiles {
		switch {
		case s.Animals && x >= 42:
			w.add([]string{"Cat", "Rat", "Rooster", "Centipede"}[x-42], 1)
		case s.Flowers && (x == 34+w.Seat || x == 38+w.Seat):
			w.add("Seat flower", 1)
		}
	}
	for _, c := range combinations(w.Seat, s) {
		if c.complete(tiles) {
			w.add(c.name, c.tai)
		}
	}
}

func (g *Game) flowerWin(i, drawer int) {
	reason := "七抢一"
	if i == drawer {
		reason = "八仙过海"
		drawer = -1
	}
	tai := g.Settings.Cap
	if tai == 0 {
		tai = 8
	}
	w := Winner{Seat: i, Hand: slices.Clone(g.Seats[i].Bonus)}
	w.add(reason, tai)
	g.settle(w, drawer, reason)
	g.Phase = "end"
}
