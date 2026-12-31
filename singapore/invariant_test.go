package singapore

import (
	"encoding/json"
	"reflect"
	"testing"
)

func balanced(rows [][3]int, want [4]int) bool {
	var net [4]int
	for _, r := range rows {
		net[r[0]] -= r[2]
		net[r[1]] += r[2]
	}
	return net == want
}
func TestDetectDuplicate(t *testing.T) {
	one := [][3]int{{0, 1, 3}}
	want := [4]int{-3, 3, 0, 0}
	if !balanced(one, want) || balanced(append(one, one[0]), want) {
		t.Fatal("duplicate payment undetected")
	}
}

func conserved(g *Game) bool {
	var seen [46]int
	add := func(xs []int) {
		for _, x := range xs {
			seen[x]++
		}
	}
	add(g.Wall)
	for i, s := range g.Seats {
		add(g.Hands[i])
		add(s.Discards)
		add(s.Bonus)
		for _, m := range s.Melds {
			add(m.Tiles)
		}
	}
	for x, n := range seen {
		if x < 34 && n != 4 || x >= 34 && n != 1 {
			return false
		}
	}
	return true
}

func TestSeededPlayAndReplay(t *testing.T) {
	for seed := range int64(128) {
		g := New(Wall(seed), Default())
		replay := New(Wall(seed), Default())
		if seed == 0 {
			extra := append(g.Wall, 0)
			saved := g.Wall
			g.Wall = extra
			if conserved(g) {
				t.Fatal("extra tile undetected")
			}
			g.Wall = saved
		}
		for step := 0; ; step++ {
			if step > 500 || !conserved(g) {
				t.Fatalf("seed %d step %d invalid state", seed, step)
			}
			var net [4]int
			for i, s := range g.Seats {
				net[i] = s.Net
			}
			if net[0]+net[1]+net[2]+net[3] != 0 {
				t.Fatalf("unbalanced %v", net)
			}
			totals(t, g, net)
			if g.Phase == "end" {
				break
			}
			moved := false
			for n := range 4 {
				i := (n + step) % 4
				v := g.View(i)
				if len(v.Choices) == 0 {
					continue
				}
				choice := Bot(v)
				if choice < 0 || choice >= len(v.Choices) {
					t.Fatalf("illegal bot choice for %v", v)
				}
				if g.Apply(i, choice) != nil || replay.Apply(i, choice) != nil {
					t.Fatalf("seed %d step %d rejected", seed, step)
				}
				moved = true
				break
			}
			if !moved {
				t.Fatal("stuck", g)
			}
			if step%16 == 0 {
				raw, err := json.Marshal(replay)
				if err != nil {
					t.Fatal(err)
				}
				replay = new(Game)
				if err := json.Unmarshal(raw, replay); err != nil {
					t.Fatal(err)
				}
			}
		}
		if !reflect.DeepEqual(g, replay) {
			t.Fatalf("seed %d diverged", seed)
		}
	}
}
func TestSeatPrivacy(t *testing.T) {
	g := New(Wall(42), Default())
	g.Drawn = 13
	before, _ := json.Marshal(g.View(1))
	g.Wall = Wall(34)[:len(g.Wall)]
	g.Hands[0] = zero()
	g.Replies[2] = Action{Kind: "win"}
	after, _ := json.Marshal(g.View(1))
	if string(before) != string(after) {
		t.Fatal("other seat data visible")
	}
	if g.View(1).Drawn != -1 || len(g.View(1).Choices) != 0 {
		t.Fatal("other seat choice visible")
	}
	if g.Apply(1, 0) == nil || g.Apply(-1, 0) == nil || g.Apply(0, -1) == nil {
		t.Fatal("illegal action accepted")
	}
}
