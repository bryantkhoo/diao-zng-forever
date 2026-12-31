package singapore

import (
	"encoding/json"
	"slices"
	"testing"
)

func pick(v View, kind string) int {
	return slices.IndexFunc(v.Choices, func(a Action) bool { return a.Kind == kind })
}
func play(t *testing.T, g *Game, i int, kind string) {
	t.Helper()
	v := g.View(i)
	if err := g.Apply(i, pick(v, kind)); err != nil {
		t.Fatalf("%s for seat %d: %v, view %+v", kind, i, err, v)
	}
}
func totals(t *testing.T, g *Game, want [4]int) {
	t.Helper()
	var rows [][3]int
	for _, p := range g.Ledger {
		rows = append(rows, [3]int{p.From, p.To, p.Amount})
	}
	if !balanced(rows, want) {
		t.Fatalf("ledger %v expected %v", g.Ledger, want)
	}
	for i, s := range g.Seats {
		if s.Net != want[i] {
			t.Fatalf("seat %d: got %d, want %d", i, s.Net, want[i])
		}
	}
}
func empty() *Game {
	return &Game{Settings: Default(), Table: Table{Phase: "turn", Last: -1, From: -1}, Liable: -1, Drawn: -1}
}

func zero() []int { return []int{0, 1, 2, 9, 10, 11, 12, 13, 14, 18, 19, 20, 24, 24} }
func TestCatMinimum(t *testing.T) {
	g := empty()
	g.Hands[0] = zero()
	g.Seats[0].Bonus = []int{42}
	g.Settings.Min = 2
	if pick(g.View(0), "win") >= 0 {
		t.Fatal("cat reached two tai")
	}
	g.Settings.Min = 1
	play(t, g, 0, "win")
	totals(t, g, [4]int{3, -1, -1, -1})
}

func TestFourTai(t *testing.T) {
	hand := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 1, 2, 3, 5, 5}
	g := empty()
	g.Hands[1] = hand[:13]
	g.Hands[0] = []int{5}
	play(t, g, 0, "discard")
	play(t, g, 1, "win")
	totals(t, g, [4]int{-24, 24, 0, 0})
	g = empty()
	g.Turn = 1
	g.Hands[1] = hand
	play(t, g, 1, "win")
	totals(t, g, [4]int{-8, 24, -8, -8})
}

func eastDiscard(t *testing.T, north []int) *Game {
	g := empty()
	g.Hands[0] = []int{24}
	g.Hands[1] = []int{0, 1, 2, 3, 4, 5, 31, 31, 31, 32, 32, 32, 24}
	g.Hands[2] = []int{9, 10, 11, 12, 13, 14, 33, 33, 33, 29, 29, 29, 24}
	g.Seats[2].Bonus = []int{42}
	g.Hands[3] = north
	if north != nil && north[0] == 18 {
		g.Seats[3].Bonus = []int{43}
	}
	play(t, g, 0, "discard")
	return g
}

func TestProximity(t *testing.T) {
	g := eastDiscard(t, nil)
	play(t, g, 2, "win")
	if g.Apply(2, 0) == nil {
		t.Fatal("second response accepted")
	}
	play(t, g, 1, "win")
	totals(t, g, [4]int{-6, 6, 0, 0})
	before, _ := json.Marshal(g)
	if g.Apply(1, 0) == nil {
		t.Fatal("duplicate settlement accepted")
	}
	after, _ := json.Marshal(g)
	if string(before) != string(after) {
		t.Fatal("invalid action changed state")
	}
}
func TestTripleWin(t *testing.T) {
	g := eastDiscard(t, []int{18, 19, 20, 21, 22, 23, 18, 19, 20, 21, 22, 23, 24})
	play(t, g, 3, "win")
	play(t, g, 2, "win")
	play(t, g, 1, "win")
	totals(t, g, [4]int{-84, 12, 24, 48})
	for i, n := range []int{3, 4, 5} {
		if g.Winners[i].Tai != n {
			t.Fatal(g.Winners)
		}
	}
}
func TestTripleEligibility(t *testing.T) {
	g := eastDiscard(t, zero()[:13])
	if pick(g.View(3), "win") >= 0 {
		t.Fatal("North cannot qualify")
	}
	play(t, g, 1, "win")
	play(t, g, 2, "win")
	totals(t, g, [4]int{-6, 6, 0, 0})
}

func TestPassedWin(t *testing.T) {
	g := empty()
	g.Hands[0] = []int{2}
	g.Hands[1] = []int{3, 4, 9, 10, 11, 12, 13, 14, 18, 19, 20, 24, 24}
	g.Seats[1].Bonus = []int{42}
	g.Hands[2] = []int{2, 2, 5}
	g.Hands[3] = []int{5, 5}
	g.Wall = []int{28, 29, 5}
	play(t, g, 0, "discard")
	if pick(g.View(1), "win") < 0 {
		t.Fatal("expected legal win")
	}
	play(t, g, 1, "pass")
	play(t, g, 2, "pong")
	play(t, g, 2, "discard")
	if g.Phase != "claim" || g.Last != 5 || !g.Passed[1] || pick(g.View(1), "win") >= 0 {
		t.Fatal("pass restriction cleared before draw")
	}
	play(t, g, 3, "pass")
	play(t, g, 3, "discard")
	play(t, g, 0, "discard")
	if g.Turn != 1 || g.Passed[1] || pick(g.View(1), "win") < 0 {
		t.Fatal("self draw unavailable")
	}
	g.Hands[1] = g.Hands[1][:13]
	g.Turn = 0
	g.Phase = "claim"
	g.Last = 2
	if pick(g.View(1), "win") < 0 {
		t.Fatal("discard still blocked")
	}
}

func opening(first []int, back ...int) []int {
	var wall []int
	for n := range 46 {
		copies := 4
		if n >= 34 {
			copies = 1
		}
		for _, x := range first {
			if n == x {
				copies--
			}
		}
		if slices.Contains(back, n) {
			copies--
		}
		for range copies {
			wall = append(wall, n)
		}
	}
	wall = append(first, wall...)
	return append(wall, back...)
}

func TestOriginalAnimals(t *testing.T) {
	g := New(opening([]int{42, 43, 44, 45}, 0, 1, 2, 3), Default())
	totals(t, g, [4]int{24, -8, -8, -8})
	w := Winner{}
	w.bonus([]int{42, 43, 44, 45}, g.Settings)
	if w.Tai != 4 {
		t.Fatal(w)
	}
}
func TestOpeningReplacement(t *testing.T) {
	g := New(opening([]int{35, 42}, 0, 1, 43), Default())
	totals(t, g, [4]int{3, -1, -1, -1})
}
func TestSevenStealsOne(t *testing.T) {
	g := empty()
	g.Turn = 1
	g.Seats[0].Bonus = []int{34, 35, 36, 37, 39, 40, 41}
	g.Wall = []int{38}
	g.draw(1, false)
	totals(t, g, [4]int{57, -51, -3, -3})
	if g.Phase != "end" || g.flowers(0) != 8 {
		t.Fatal(g)
	}
}
func TestExposedChain(t *testing.T) {
	g := empty()
	g.Hands[0] = []int{31}
	g.Hands[1] = []int{31, 31, 31, 8, 8, 8, 0, 1, 2, 9, 10, 11, 24}
	g.Wall = []int{24, 8, 34}
	play(t, g, 0, "discard")
	play(t, g, 1, "kong")
	play(t, g, 1, "concealed")
	totals(t, g, [4]int{-5, 9, -2, -2})
	play(t, g, 1, "win")
	totals(t, g, [4]int{-17, 21, -2, -2})
	if g.Winners[0].Tai != 3 {
		t.Fatal(g.Winners)
	}
}
func TestRobZero(t *testing.T) {
	g := empty()
	g.Seats[0].Melds = []Action{identical("pong", 0, 3)}
	g.Hands[0] = []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	g.Hands[1] = zero()[1:]
	g.Wall = []int{25}
	play(t, g, 0, "added")
	play(t, g, 1, "win")
	totals(t, g, [4]int{-3, 3, 0, 0})
	if len(g.Wall) != 1 || g.Seats[0].Melds[0].Kind != "pong" {
		t.Fatal("robbed declaration completed")
	}
}

func TestOrphansDuplicate(t *testing.T) {
	g := empty()
	g.Hands[0] = []int{0, 8, 9, 17, 18, 26, 27, 28, 29, 30, 31, 32, 33, 1}
	if pick(g.View(0), "win") >= 0 {
		t.Fatal("nonterminal extra accepted")
	}
	g.Hands[0][13] = 33
	if pick(g.View(0), "win") < 0 {
		t.Fatal("honour duplicate rejected")
	}
}

func TestEastOpeningFlower(t *testing.T) {
	hand := zero()
	hand[0] = 35
	g := New(opening(hand, 0), Default())
	play(t, g, 0, "win")
	totals(t, g, [4]int{3, -1, -1, -1})
}

func TestSpecialFlowerSettings(t *testing.T) {
	s := Default()
	s.Cap, s.Stake, s.Flowers, s.Split = 0, 2, false, true
	g := New(opening([]int{34, 35, 36, 37, 38, 39, 40, 41}), s)
	totals(t, g, [4]int{768, -256, -256, -256})
	if g.Winners[0].Tai != 8 {
		t.Fatal(g.Winners)
	}
	first := []int{34, 35, 36, 37, 38, 39, 40, 1, 2, 3, 4, 5, 6, 7, 41}
	g = New(opening(first, 8, 9, 10, 11, 12, 13, 14, 15), s)
	if g.Phase != "turn" || g.flowers(0) != 7 || g.flowers(1) != 1 {
		t.Fatal("opening split ended play")
	}
	totals(t, g, [4]int{})
}

func TestRobConcealed(t *testing.T) {
	g := empty()
	g.Hands[0] = []int{0, 0, 0, 0}
	g.Hands[1] = zero()[1:]
	g.Hands[2] = []int{8, 9, 17, 18, 26, 27, 28, 29, 30, 31, 32, 33, 33}
	g.Settings.Cap = 6
	g.Settings.Split = true
	play(t, g, 0, "concealed")
	if len(g.View(1).Choices) > 0 {
		t.Fatal("standard hand may not rob concealed Kong")
	}
	play(t, g, 2, "win")
	totals(t, g, [4]int{-96, 0, 96, 0})
}
func TestAlternateSettings(t *testing.T) {
	g := eastDiscard(t, nil)
	g.Settings.Split = true
	g.Settings.Stake = 5
	play(t, g, 1, "win")
	play(t, g, 2, "pass")
	totals(t, g, [4]int{-10, 30, -10, -10})
	g = empty()
	g.Settings.Instant = false
	g.Hands[0] = []int{0, 0, 0, 0}
	play(t, g, 0, "concealed")
	if g.Phase != "end" || len(g.Winners) != 0 {
		t.Fatal("required draw impossible")
	}
	totals(t, g, [4]int{})
}

func TestKongIsNotADiscard(t *testing.T) {
	g := empty()
	g.Last, g.From = 10, 2
	g.Hands[0] = []int{5, 5, 5, 5}
	g.Wall = []int{22}
	play(t, g, 0, "concealed")
	if v := g.View(1); v.Last != 10 || v.From != 2 {
		t.Fatal("replacement replaced last discard with Kong")
	}
}
