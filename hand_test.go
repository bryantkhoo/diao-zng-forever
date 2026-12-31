package main

import (
	"context"
	"encoding/json"
	"os"
	"slices"
	"testing"

	sg "dzf/singapore"
)

func accept(t *testing.T, s *state, e event) {
	t.Helper()
	if err := s.apply(e); err != nil {
		t.Fatalf("%s seat %d action %d: %v", e.Input.Type, e.Actor, s.Seq, err)
	}
}

func start(t *testing.T, seed int64) state {
	t.Helper()
	s := empty("test", 0)
	for i := range 4 {
		accept(t, &s, event{Actor: i, Input: guest(Command{Type: "join", Name: "Friend"})})
	}
	accept(t, &s, event{At: 1000, Wall: sg.Wall(seed), Input: Command{Type: "deal"}})
	return s
}

func play(i, idx, decision int, at int64) event {
	return event{Actor: i, At: at, Source: "human", Input: Command{Type: "play", Choice: &idx, Decision: decision}}
}

func TestClock(t *testing.T) {
	s := start(t, 1)
	if s.Deadline != 16000 {
		t.Fatal("turn duration")
	}
	first, _ := s.next()
	v := s.Game.View(0)
	if first.At != 76000 || v.Choices[*first.Input.Choice].Tile != 13 {
		t.Fatal("opening fallback")
	}
	// Looking at the tile does not generate any server command.
	late := play(0, *first.Input.Choice, s.Decision, 76000)
	if s.apply(late) == nil {
		t.Fatal("accepted expired human action")
	}
	accept(t, &s, first)
	if s.Misses[0] != 1 || s.Players[0].Reserve != 0 {
		t.Fatal("reserve not exhausted")
	}
	var claim, draw bool
	for n := 0; n < 100 && (!claim || !draw || !s.Players[0].Away); n++ {
		e, ok := s.next()
		if !ok {
			t.Fatal("missing timer")
		}
		v := s.Game.View(e.Actor)
		a := v.Choices[*e.Input.Choice]
		before := s.Misses[e.Actor]
		reserve := s.Players[e.Actor].Reserve
		if v.Phase != "turn" && e.Source == "timeout" {
			claim = true
			if a.Kind != "pass" || e.At != s.Deadline {
				t.Fatal("claim timeout")
			}
		}
		if v.Drawn >= 0 && e.Source == "timeout" {
			draw = true
			if a.Kind != "discard" || a.Tile != v.Drawn {
				t.Fatal("wrong auto discard")
			}
		}
		accept(t, &s, e)
		if v.Phase != "turn" && (before != s.Misses[e.Actor] || reserve != s.Players[e.Actor].Reserve) {
			t.Fatal("claim spent turn")
		}
	}
	if !claim || !draw || !s.Players[0].Away || s.Misses[0] != 2 {
		t.Fatal("did not exercise claim, draw and two misses")
	}
}

func TestAwayAndReturn(t *testing.T) {
	s := start(t, 3)
	old, _ := s.next()
	accept(t, &s, event{At: 6000, Input: Command{Type: "away", Away: true}})
	bot, _ := s.next()
	if bot.Source != "bot" || bot.At != 6000 || s.apply(play(0, 0, s.Decision, 6000)) == nil {
		t.Fatal("away control")
	}
	accept(t, &s, bot)
	accept(t, &s, event{At: 6100, Input: Command{Type: "away"}})
	if s.apply(old) == nil || s.Players[0].Away {
		t.Fatal("stale action or failed return")
	}
	for range 60 {
		e, ok := s.next()
		if !ok {
			break
		}
		if e.Actor == 0 && s.Game.View(0).Phase == "turn" {
			if e.Source != "timeout" {
				t.Fatal("bot retained control")
			}
			accept(t, &s, play(0, *e.Input.Choice, s.Decision, s.Deadline+11000))
			if s.Players[0].Reserve != 49000 || s.Misses[0] != 0 {
				t.Fatal("reserve usage")
			}
			return
		}
		accept(t, &s, e)
	}
	t.Fatal("no human turn")
}

func TestPermissions(t *testing.T) {
	s := start(t, 2)
	before, _ := json.Marshal(s)
	for _, e := range []event{
		play(1, 0, s.Decision, 1100), play(0, -1, s.Decision, 1100), play(0, 0, s.Decision-1, 1100),
		{Input: Command{Type: "settings", Settings: sg.Default()}},
		{Actor: 1, Input: Command{Type: "deal", Decision: s.Decision}, Wall: sg.Wall(9)},
	} {
		if s.apply(e) == nil {
			t.Fatal("invalid command accepted")
		}
	}
	after, _ := json.Marshal(s)
	if string(before) != string(after) {
		t.Fatal("rejected command mutated state")
	}
}

func same(t *testing.T, a, b state) {
	t.Helper()
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	if string(x) != string(y) {
		t.Fatalf("state mismatch at %d and %d", a.Seq, b.Seq)
	}
}

func TestRecovery(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to a disposable PostgreSQL database")
	}
	ctx := context.Background()
	db, err := open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.pool.Close()
	code := random(8)
	defer func() {
		_, err := db.pool.Exec(ctx, "DELETE FROM dzf_actions WHERE code=$1", code)
		if err != nil {
			t.Error(err)
		}
	}()
	live, control := empty(code, 0), empty(code, 0)
	submit := func(e event) {
		t.Helper()
		if err := live.commit(db, e); err != nil {
			t.Fatal(err)
		}
		accept(t, &control, e)
		same(t, live, control)
	}
	submit(event{Input: guest(Command{Type: "create", Name: "Lin"})})
	submit(event{Actor: 1, Input: guest(Command{Type: "join", Name: "May"})})
	submit(event{At: 1000, Input: Command{Type: "deal"}, Wall: sg.Wall(1)})
	restarted := false
	for n := 0; n < 500 && live.active(); n++ {
		e, ok := live.next()
		if !ok {
			t.Fatal("timer missing")
		}
		submit(e)
		if !restarted && len(live.Game.View(0).Ledger) > 0 && live.active() && live.Seq%20 != 0 {
			if err := db.append(live, e); err == nil {
				t.Fatal("duplicate persisted")
			}
			saved, err := db.restore(ctx)
			if err != nil {
				t.Fatal(err)
			}
			live = saved[code]
			same(t, live, control)
			restarted = true
			t.Logf("recovered after payment at action %d", live.Seq)
		}
	}
	if live.active() || !restarted {
		t.Fatal("missing restart or settlement")
	}
	saved, err := db.restore(ctx)
	if err != nil {
		t.Fatal(err)
	}
	same(t, saved[code], control)
	for i, p := range live.Players {
		if p.Session != live.Game.View(i).Seats[i].Net {
			t.Fatal("incorrect session")
		}
	}
	prior := live.Players
	submit(event{At: 9999999, Input: Command{Type: "deal", Decision: live.Decision}, Wall: sg.Wall(5)})
	if live.Round != 2 {
		t.Fatal("no rematch")
	}
	for i, p := range live.Players {
		if p.Session != prior[i].Session || p.Reserve != 60000 {
			t.Fatal("lost session or reserve")
		}
	}
}

func TestSimultaneousClaims(t *testing.T) {
	// Seed search avoids a private game fixture. Resolve any first discard
	// with simultaneous responses with staggered replies and a late retry.
	for seed := int64(0); seed < 200; seed++ {
		s := start(t, seed)
		first, _ := s.next()
		accept(t, &s, first)
		if s.Game.Phase != "claim" {
			continue
		}
		var actors []int
		for i := range 4 {
			if len(s.Game.View(i).Choices) > 0 {
				actors = append(actors, i)
			}
		}
		if len(actors) < 2 {
			continue
		}
		original := s.Deadline
		id := s.Decision
		if original != first.At+5000 {
			t.Fatal("claim window")
		}
		reply := play(actors[1], 0, id, original-1000)
		accept(t, &s, reply)
		if s.Decision != id || s.Deadline != original || s.apply(reply) == nil {
			t.Fatal("duplicate claim or deadline reset")
		}
		if s.apply(play(actors[0], 0, id, original)) == nil {
			t.Fatal("accepted expired claim")
		}
		for s.Decision == id {
			e, ok := s.next()
			if !ok || e.At != original || e.Source != "timeout" {
				t.Fatal("lost simultaneous timeout")
			}
			accept(t, &s, e)
		}
		if s.apply(reply) == nil {
			t.Fatal("repeated settled claim")
		}
		return
	}
	t.Fatal("could not find simultaneous claims")
}

func TestGuestAndAuntie(t *testing.T) {
	s := empty("room", 0)
	for i := range 3 {
		accept(t, &s, event{Actor: i, Input: guest(Command{Type: "join", Name: "Lin", Look: 4})})
	}
	if p := s.Players[3]; !p.Bot || p.Name != "Auntie May" {
		t.Fatal("missing regular")
	}
}

func TestLateGuest(t *testing.T) {
	s := empty("room", 0)
	for i := range 2 {
		accept(t, &s, event{Actor: i, Input: guest(Command{Type: "join", Name: "Original"})})
	}
	accept(t, &s, event{Wall: sg.Wall(1), Input: Command{Type: "deal"}})
	for s.active() {
		e, ok := s.next()
		if !ok {
			t.Fatal("missing decision")
		}
		accept(t, &s, e)
	}
	original := s.Players
	for _, i := range []int{3, 2} {
		accept(t, &s, event{Actor: i, Input: guest(Command{Type: "join", Name: "New guest"})})
	}
	r := room{state: s}
	for i := range 4 {
		r.clients[i] = &client{out: make(chan []byte, 1)}
	}
	r.broadcast()
	for i, p := range r.clients {
		var v struct {
			Game   *sg.View
			Result *[4]Player
		}
		if err := json.Unmarshal(<-p.out, &v); err != nil {
			t.Fatal(err)
		}
		if i >= 2 && v.Game != nil && len(v.Game.Hand) > 0 {
			t.Error("guest received previous player's hand")
		}
		if v.Result == nil || *v.Result != original {
			t.Error("result no longer belongs to original roster")
		}
		if i < 2 && (v.Game == nil || v.Game.Phase != "end") {
			t.Fatal("lost result")
		}
	}
}

func TestAwayCannotRescueExpiredPong(t *testing.T) {
	s := start(t, 72)
	for range 2 {
		e, _ := s.next()
		accept(t, &s, e)
	}
	e, ok := s.next()
	if !ok || e.Actor != 3 || e.At != 81000 || s.Game.Phase != "claim" {
		t.Fatal("expected simultaneous claims")
	}
	if s.apply(event{At: e.At + 1, Actor: 3, Input: Command{Type: "away", Away: true}}) == nil {
		next, _ := s.next()
		t.Fatalf("control changed before outstanding timeout, next action %s", s.Game.View(3).Choices[*next.Input.Choice].Kind)
	}
	accept(t, &s, e)
	accept(t, &s, event{At: e.At + 1, Actor: 3, Input: Command{Type: "away", Away: true}})
}

func TestSocketSeatProjection(t *testing.T) {
	s := start(t, 7)
	r := room{state: s}
	for i := range 4 {
		r.clients[i] = &client{out: make(chan []byte, 1)}
	}
	for step := 0; step < 20; step++ {
		r.broadcast()
		for i, p := range r.clients {
			var v struct {
				Game  sg.View
				Token string
				You   int
			}
			if err := json.Unmarshal(<-p.out, &v); err != nil {
				t.Fatal(err)
			}
			if v.You != i || v.Token != r.Tokens[i] || !slices.Equal(v.Game.Hand, r.Game.Hands[i]) {
				t.Fatalf("private data for wrong seat at step %d seat %d", step, i)
			}
		}
		e, ok := r.next()
		if !ok {
			break
		}
		accept(t, &r.state, e)
	}
}
