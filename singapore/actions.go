package singapore

import (
	"errors"
	"slices"
)

func count(hand []int) (c [34]int) {
	for _, x := range hand {
		c[x]++
	}
	return
}

func identical(kind string, x, n int) Action {
	return Action{kind, x, slices.Repeat([]int{x}, n)}
}

func (g *Game) choices(i int) []Action {
	if g.Phase == "end" || g.Replies[i].Kind != "" {
		return nil
	}
	var out []Action
	hand := g.Hands[i]
	c := count(hand)
	if g.Phase == "turn" {
		if i != g.Turn {
			return nil
		}
		if !g.AfterMeld {
			if _, ok := g.evaluate(i); ok {
				out = append(out, Action{Kind: "win", Tile: -1})
			}
			for x, n := range c {
				if n == 4 {
					out = append(out, identical("concealed", x, 4))
				}
			}
			for _, m := range g.Seats[i].Melds {
				if m.Kind == "pong" && c[m.Tile] > 0 {
					out = append(out, identical("added", m.Tile, 4))
				}
			}
		}
		for j := range hand {
			out = append(out, Action{Kind: "discard", Tile: j})
		}
		return out
	}
	if i == g.Turn {
		return nil
	}
	x := g.Last
	if !g.Passed[i] {
		if _, ok := g.evaluate(i); ok {
			out = append(out, Action{Kind: "win", Tile: x})
		}
	}
	if g.Phase == "claim" {
		if c[x] >= 3 {
			out = append(out, identical("kong", x, 4))
		}
		if c[x] >= 2 {
			out = append(out, identical("pong", x, 3))
		}
		if x < 27 && i == (g.Turn+1)%4 {
			c[x]++
			for lo := max(x-2, x/9*9); lo <= min(x, x/9*9+6); lo++ {
				if c[lo] > 0 && c[lo+1] > 0 && c[lo+2] > 0 {
					out = append(out, Action{"chow", x, []int{lo, lo + 1, lo + 2}})
				}
			}
		}
	}
	if len(out) > 0 {
		out = append(out, Action{Kind: "pass", Tile: x})
	}
	return out
}

// Apply validates against the currently available choices. The caller binds
// the seat and decision ID to a connection before supplying an index.
func (g *Game) Apply(i, choice int) error {
	if i < 0 || i >= 4 {
		return errors.New("invalid seat")
	}
	opts := g.choices(i)
	if choice < 0 || choice >= len(opts) {
		return errors.New("invalid choice")
	}
	a := opts[choice]
	if g.Phase != "turn" {
		if a.Kind != "win" && opts[0].Kind == "win" {
			g.Passed[i] = true
		}
		g.Replies[i] = a
	} else {
		switch a.Kind {
		case "win":
			g.win([]int{i})
			return nil
		case "discard":
			x := g.Hands[i][a.Tile]
			g.Hands[i] = slices.Delete(g.Hands[i], a.Tile, a.Tile+1)
			g.Seats[i].Discards = append(g.Seats[i].Discards, x)
			g.Replaced, g.Kongs, g.Liable, g.AfterMeld = false, 0, -1, false
			g.Phase, g.Last, g.From = "claim", x, i
		default:
			g.Proposed = a
			g.Phase, g.Last, g.From = "rob", a.Tile, i
		}
		g.Drawn = -1
	}
	g.resolve()
	return nil
}

func (g *Game) resolve() {
	var winners []int
	claimant := -1
	for d := 1; d <= 3; d++ {
		i := (g.Turn + d) % 4
		if len(g.choices(i)) > 0 {
			return
		}
		switch g.Replies[i].Kind {
		case "win":
			winners = append(winners, i)
		case "pong", "kong":
			if claimant < 0 || g.Replies[claimant].Kind == "chow" {
				claimant = i
			}
		case "chow":
			if claimant < 0 {
				claimant = i
			}
		}
	}
	defer func() { g.Replies = [4]Action{}; g.Proposed = Action{} }()
	if len(winners) > 0 {
		if len(winners) == 2 {
			winners = winners[:1]
		}
		g.win(winners)
		return
	}
	if g.Phase == "rob" {
		g.meld(g.Turn, g.Proposed)
	} else if claimant >= 0 {
		src := &g.Seats[g.Turn]
		src.Discards = src.Discards[:len(src.Discards)-1]
		g.meld(claimant, g.Replies[claimant])
	} else {
		g.Phase = "turn"
		g.Turn = (g.Turn + 1) % 4
		g.draw(g.Turn, false)
	}
}

func (g *Game) meld(i int, a Action) {
	seat := &g.Seats[i]
	g.Turn, g.Phase = i, "turn"
	needed := count(a.Tiles)
	switch a.Kind {
	case "added":
		needed[a.Tile] = 1
		for n, m := range seat.Melds {
			if m.Kind == "pong" && m.Tile == a.Tile {
				seat.Melds[n] = a
			}
		}
	default:
		if a.Kind != "concealed" {
			needed[a.Tile]--
		}
		seat.Melds = append(seat.Melds, a)
	}
	g.Hands[i] = slices.DeleteFunc(g.Hands[i], func(x int) bool {
		if needed[x] == 0 {
			return false
		}
		needed[x]--
		return true
	})
	switch a.Kind {
	case "chow", "pong":
		g.AfterMeld = true
		return
	case "kong":
		g.Liable = g.From
		g.instant(g.From, i, 3, "Exposed Kong")
	case "added":
		g.instant(-1, i, 1, "Added Kong")
	case "concealed":
		g.instant(-1, i, 2, "Concealed Kong")
	}
	g.Kongs++
	g.draw(i, true)
}

// Bot uses only choices and tiles visible to the acting seat. Keep pairs
// and nearby suited tiles. Break ties in server deal order.
func Bot(v View) int {
	best, low := -1, 100
	for j, a := range v.Choices {
		if a.Kind != "discard" {
			return j
		}
		n := 0
		x := v.Hand[a.Tile]
		for _, y := range v.Hand {
			if y == x {
				n += 5
			} else if y < 27 && x/9 == y/9 {
				n += max(0, 3-(max(x, y)-min(x, y)))
			}
		}
		if n < low {
			best, low = j, n
		}
	}
	return best
}
