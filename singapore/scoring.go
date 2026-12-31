package singapore

import (
	"fmt"
	"slices"
)

func orphans(c [34]int) bool {
	paired := false
	for _, x := range []int{0, 8, 9, 17, 18, 26, 27, 28, 29, 30, 31, 32, 33} {
		if c[x] == 2 {
			paired = true
		}
		if c[x] == 0 {
			return false
		}
	}
	return paired
}

// Try both decompositions when the lowest remaining rank could start
// either a Chow or a Pong. Honours can never start a Chow.
func sets(c [34]int) bool {
	for x, n := range c {
		if n == 0 {
			continue
		}
		if n >= 3 {
			c[x] -= 3
			if sets(c) {
				return true
			}
			c[x] += 3
		}
		if x < 27 && x%9 <= 6 && c[x+1] > 0 && c[x+2] > 0 {
			c[x]--
			c[x+1]--
			c[x+2]--
			return sets(c)
		}
		return false
	}
	return true
}

func standard(c [34]int) bool {
	for x, n := range c {
		if n >= 2 {
			c[x] -= 2
			if sets(c) {
				return true
			}
			c[x] += 2
		}
	}
	return false
}

func (w *Winner) add(label string, tai int) {
	if tai > 0 {
		w.Tai += tai
		w.Breakdown = append(w.Breakdown, fmt.Sprintf("%s +%d", label, tai))
	}
}

func (g *Game) evaluate(i int) (Winner, bool) {
	w := Winner{Seat: i, Hand: slices.Clone(g.Hands[i])}
	if g.Phase != "turn" {
		w.Hand = append(w.Hand, g.claimTile())
	}
	melds := g.Seats[i].Melds
	c := count(w.Hand)
	if len(w.Hand)+3*len(melds) != 14 {
		return w, false
	}
	switch {
	case orphans(c):
		w.add("Thirteen Orphans", 5)
	case g.Proposed.Kind == "concealed" || !standard(c):
		return w, false
	default:
		// Only the all-triplets pattern depends on the interpretation of
		// suited tiles. It is possible exactly when the concealed tiles are
		// triplets and a single pair and no declared set is a Chow.
		triplets := true
		for _, n := range c {
			if n != 0 && n != 3 && n != 2 {
				triplets = false
			}
		}
		pairs := 0
		for _, n := range c {
			if n == 2 {
				pairs++
			}
		}
		for _, m := range melds {
			if m.Kind == "chow" {
				triplets = false
			}
			for _, x := range m.Tiles {
				c[x]++
			}
		}
		if triplets && pairs == 1 {
			w.add("All triplets", 2)
		}
		var suits [4]bool
		for x, n := range c {
			if n > 0 {
				suits[x/9] = true
			}
			if n >= 3 {
				if x == 27+i {
					w.add("Seat wind", 1)
				}
				if x >= 31 {
					w.add([]string{"Red dragon", "Green dragon", "White dragon"}[x-31], 1)
				}
			}
		}
		suited := 0
		for _, ok := range suits[:3] {
			if ok {
				suited++
			}
		}
		if suited == 1 {
			if suits[3] {
				w.add("One suit with honours", 2)
			} else {
				w.add("One suit", 4)
			}
		}
	}
	w.bonus(g.Seats[i].Bonus, g.Settings)
	switch g.Phase {
	case "rob":
		w.add("Robbing a Kong", 1)
	case "turn":
		if g.Kongs > 0 {
			w.add("Kong replacement", g.Kongs)
		} else if g.Replaced {
			w.add("Bonus replacement", 1)
		}
	}
	return w, w.Tai >= g.Settings.Min
}

func (g *Game) win(indices []int) {
	payer := -1
	reason := "Self-draw"
	switch g.Phase {
	case "claim":
		reason = "Discard"
		if !g.Settings.Split || len(indices) == 3 {
			payer = g.From
		}
	case "rob":
		payer = g.Turn
		reason = "Robbing a Kong"
	case "turn":
		if g.Liable >= 0 {
			payer = g.Liable
			reason = "Exposed Kong replacement"
		}
	}
	for _, i := range indices {
		w, _ := g.evaluate(i)
		if len(indices) == 3 {
			w.add("Triple win", 1)
		}
		if cap := g.Settings.Cap; cap > 0 && w.Tai > cap {
			w.Tai = cap
			w.Breakdown = append(w.Breakdown, fmt.Sprintf("Capped at %d", cap))
		}
		g.settle(w, payer, reason)
	}
	g.Phase = "end"
}

func (g *Game) settle(w Winner, payer int, reason string) {
	g.Winners = append(g.Winners, w)
	units := 1 << (w.Tai - 1)
	if payer >= 0 {
		units *= 3
	}
	g.pay(payer, w.Seat, units, fmt.Sprintf("%s · %d tai", reason, w.Tai))
}

func (g *Game) instant(payer, to, units int, reason string) {
	if g.Settings.Instant {
		g.pay(payer, to, units, reason)
	}
}

// A negative payer charges each opponent the given number of units.
func (g *Game) pay(payer, to, units int, reason string) {
	amount := units * g.Settings.Stake
	for from := range 4 {
		if from == to || payer >= 0 && from != payer {
			continue
		}
		g.Seats[from].Net -= amount
		g.Seats[to].Net += amount
		g.Ledger = append(g.Ledger, Transfer{from, to, amount, reason})
	}
}
