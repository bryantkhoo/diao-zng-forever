// Package singapore implements the deterministic rules for one hand.
// The server owns Game. Only View may be sent to a player or bot.
package singapore

import (
	"crypto/sha256"
	"encoding/binary"
	"math/rand/v2"
	"slices"
)

type Settings struct {
	Min     int  `json:"min"`
	Cap     int  `json:"cap"`
	Stake   int  `json:"stake"`
	Split   bool `json:"split"`
	Flowers bool `json:"flowers"`
	Animals bool `json:"animals"`
	Instant bool `json:"instant"`
}

func Default() Settings {
	return Settings{Min: 1, Cap: 5, Stake: 1, Flowers: true, Animals: true, Instant: true}
}

type Action struct {
	Kind  string `json:"kind"`
	Tile  int    `json:"tile"`
	Tiles []int  `json:"tiles"`
}
type Seat struct {
	Count    int      `json:"count"`
	Net      int      `json:"net"`
	Discards []int    `json:"discards"`
	Bonus    []int    `json:"bonus"`
	Melds    []Action `json:"melds"`
}
type Transfer struct {
	From   int    `json:"from"`
	To     int    `json:"to"`
	Amount int    `json:"amount"`
	Reason string `json:"reason"`
}
type Winner struct {
	Seat      int      `json:"seat"`
	Tai       int      `json:"tai"`
	Breakdown []string `json:"breakdown"`
	Hand      []int    `json:"hand"`
}
type Table struct {
	Phase   string     `json:"phase"`
	Turn    int        `json:"turn"`
	Last    int        `json:"last"`
	From    int        `json:"from"`
	Seats   [4]Seat    `json:"seats"`
	Ledger  []Transfer `json:"ledger"`
	Winners []Winner   `json:"winners"`
}
type View struct {
	Table
	Remaining int      `json:"remaining"`
	Drawn     int      `json:"drawn"`
	Hand      []int    `json:"hand"`
	Choices   []Action `json:"choices"`
}
type Game struct {
	Table
	Settings  Settings
	Wall      []int
	Hands     [4][]int
	Drawn     int
	AfterMeld bool
	Passed    [4]bool
	Replies   [4]Action
	Proposed  Action
	Replaced  bool
	Kongs     int
	Liable    int
}

// Wall returns kinds in front-to-back order. Suits start at 0,9,18,
// winds at 27, dragons at 31, flowers at 34 and animals at 42.
func Wall(seed int64) []int {
	var wall []int
	for n := range 34 {
		for range 4 {
			wall = append(wall, n)
		}
	}
	for n := 34; n < 46; n++ {
		wall = append(wall, n)
	}
	key := sha256.Sum256(binary.LittleEndian.AppendUint64(nil, uint64(seed)))
	rand.New(rand.NewChaCha8(key)).Shuffle(len(wall), func(i, j int) { wall[i], wall[j] = wall[j], wall[i] })
	return wall
}

// New consumes an explicit wall in seat order. Distinguish all original
// tiles from the subsequent replacement draws, even before East plays.
func New(wall []int, settings Settings) *Game {
	g := &Game{Table: Table{Phase: "turn", Last: -1, From: -1}, Drawn: -1, Liable: -1, Settings: settings, Wall: slices.Clone(wall)}
	for i := range 4 {
		n := 13
		if i == 0 {
			n++
		}
		for _, x := range g.Wall[:n] {
			if x >= 34 {
				g.expose(i, x, true)
			} else {
				g.Hands[i] = append(g.Hands[i], x)
			}
		}
		g.Wall = g.Wall[n:]
	}
	for i := range 4 {
		if g.flowers(i) == 8 {
			g.flowerWin(i, i)
			return g
		}
	}
	for i := range 4 {
		for range len(g.Seats[i].Bonus) {
			if i == 0 {
				g.Replaced = true
			}
			if !g.draw(i, true) {
				return g
			}
		}
	}
	// East's opening rack has no separate drawn tile.
	g.Drawn = -1
	return g
}

func (g *Game) claimTile() int {
	if g.Phase == "rob" {
		return g.Proposed.Tile
	}
	return g.Last
}

// View is a read-only projection. The draw index belongs to one player.
func (g *Game) View(i int) View {
	v := View{Table: g.Table, Remaining: len(g.Wall), Drawn: -1, Hand: g.Hands[i], Choices: g.choices(i)}
	if g.Phase == "rob" {
		v.Last, v.From = g.claimTile(), g.Turn
	}
	for j := range v.Seats {
		v.Seats[j].Count = len(g.Hands[j])
	}
	if i == g.Turn && g.Phase == "turn" {
		v.Drawn = g.Drawn
	}
	return v
}

func (g *Game) draw(i int, replace bool) bool {
	for len(g.Wall) > 0 {
		var x int
		if replace {
			x = g.Wall[len(g.Wall)-1]
			g.Wall = g.Wall[:len(g.Wall)-1]
		} else {
			x = g.Wall[0]
			g.Wall = g.Wall[1:]
		}
		if x < 34 {
			g.Passed[i] = false
			g.Drawn = len(g.Hands[i])
			g.Hands[i] = append(g.Hands[i], x)
			return true
		}
		if x < 42 {
			for j := range 4 {
				if g.flowers(j) == 7 {
					g.expose(j, x, false)
					g.flowerWin(j, i)
					return false
				}
			}
		}
		g.expose(i, x, false)
		if i == g.Turn {
			g.Replaced = true
		}
		replace = true
	}
	g.Phase = "end"
	return false
}
