package main

import (
	"errors"
	"slices"
	"strings"

	sg "dzf/singapore"
)

type Player struct {
	Name    string `json:"name"`
	Look    int    `json:"look"`
	Bot     bool   `json:"bot"`
	Away    bool   `json:"away"`
	Reserve int64  `json:"reserve"`
	Session int    `json:"session"`
}

// Only this projection and the requesting seat's view go over the socket.
type Table struct {
	Code     string      `json:"code"`
	Result   *[4]Player  `json:"result"`
	Players  [4]Player   `json:"players"`
	Host     int         `json:"host"`
	Settings sg.Settings `json:"settings"`
	Decision int         `json:"decision"`
	Deadline int64       `json:"deadline"`
	Round    int         `json:"round"`
}

type state struct {
	Table
	Tokens [4]string
	Misses [4]int
	Game   *sg.Game
	Seq    int
	BotAt  int64
}

type Command struct {
	Type, Code, Token, Name, Field string
	Look, Seat, Decision           int
	Choice                         *int
	Away                           bool
	Settings                       sg.Settings
}

// event adds trusted room inputs. A client cannot supply its actor or wall.
type event struct {
	Actor  int
	At     int64
	Input  Command
	Wall   []int `json:",omitempty"`
	Source string
}

func empty(code string, host int) state {
	s := state{Table: Table{Code: code, Host: host, Settings: sg.Default()}}
	for i, name := range []string{"Auntie May", "Uncle Tan", "Jo", "Kit"} {
		s.Players[i] = Player{Name: name, Look: i, Bot: true, Reserve: 60000}
	}
	return s
}

func (s *state) active() bool { return s.Game != nil && s.Game.View(0).Phase != "end" }

func valid(c sg.Settings) bool {
	return c.Min >= 1 && c.Min <= 3 && slices.Contains([]int{0, 5, 6, 8}, c.Cap) && slices.Contains([]int{1, 2, 5}, c.Stake)
}

var invalid = errors.New("This action is no longer available")

// apply only mutates a private candidate. Commit the event before publishing it.
func (s *state) apply(e event) error {
	i, c := e.Actor, e.Input
	if i < 0 || i >= 4 {
		return invalid
	}
	p := &s.Players[i]
	switch c.Type {
	case "join", "create":
		if !p.Bot || s.active() || c.Token == "" || strings.TrimSpace(c.Name) == "" || len(c.Name) > 60 || c.Look < 0 || c.Look > 4 {
			return invalid
		}
		// Keep the auntie at the table whenever at least one bot remains.
		if p.Look == 0 {
			for j, b := range s.Players {
				if i != j && b.Bot && b.Look != 0 {
					s.Players[j].Name, s.Players[j].Look = p.Name, p.Look
					break
				}
			}
		}
		s.Tokens[i] = c.Token
		*p = Player{Name: strings.TrimSpace(c.Name), Look: c.Look, Reserve: 60000}
	case "away":
		if due, ok := s.next(); ok && due.At <= e.At {
			return invalid
		}
		if p.Bot || p.Away == c.Away {
			return invalid
		}
		p.Away = c.Away
		if c.Away && s.BotAt < e.At {
			s.BotAt = e.At
		}
		if !c.Away {
			s.Misses[i] = 0
		}
	case "settings":
		if s.Host != i || s.active() || !valid(c.Settings) {
			return invalid
		}
		// Two edits can arrive from the same snapshot. Apply only the
		// selected field, preserving changes already made by the first edit.
		switch c.Field {
		case "min":
			s.Settings.Min = c.Settings.Min
		case "stake":
			s.Settings.Stake = c.Settings.Stake
		case "cap":
			s.Settings.Cap = c.Settings.Cap
		case "split":
			s.Settings.Split = c.Settings.Split
		case "flowers":
			s.Settings.Flowers = c.Settings.Flowers
		case "animals":
			s.Settings.Animals = c.Settings.Animals
		case "instant":
			s.Settings.Instant = c.Settings.Instant
		case "":
			s.Settings = c.Settings
		default:
			return invalid
		}
	case "deal":
		if s.Host != i || s.active() || c.Decision != s.Decision || len(e.Wall) != 148 {
			return invalid
		}
		s.Game = sg.New(slices.Clone(e.Wall), s.Settings)
		s.Result = nil
		s.Round++
		s.Misses = [4]int{}
		for j := range s.Players {
			s.Players[j].Reserve = 60000
		}
		s.advance(e.At)
	case "play":
		if !s.active() || c.Decision != s.Decision || c.Choice == nil {
			return invalid
		}
		v := s.Game.View(i)
		if *c.Choice < 0 || *c.Choice >= len(v.Choices) {
			return invalid
		}
		if e.Source == "human" && (p.Bot || p.Away || e.At >= s.expiry(v)) {
			return invalid
		}
		if err := s.Game.Apply(i, *c.Choice); err != nil {
			return invalid
		}
		if v.Phase == "turn" {
			if !p.Bot {
				p.Reserve = max(0, p.Reserve-max(0, e.At-s.Deadline))
			}
			if e.Source == "timeout" {
				s.Misses[i]++
				if s.Misses[i] >= 2 {
					p.Away = true
				}
			} else if e.Source == "human" {
				s.Misses[i] = 0
			}
		}
		// Responding to a claim must not reset opponents' five seconds.
		after := s.Game.View(i)
		if v.Phase == "turn" || after.Phase != v.Phase || after.Turn != v.Turn {
			s.advance(e.At)
		}
	default:
		return invalid
	}
	s.Seq++
	return nil
}

func (s *state) advance(at int64) {
	s.Decision++
	s.BotAt = at + 850
	s.Deadline = at + 5000
	v := s.Game.View(0)
	switch v.Phase {
	case "turn":
		s.Deadline = at + 15000
	case "end":
		s.Deadline = 0
		for j, seat := range v.Seats {
			s.Players[j].Session += seat.Net
		}
		finished := s.Players
		s.Result = &finished
	}
}

func (s *state) expiry(v sg.View) int64 {
	if v.Phase == "turn" {
		return s.Deadline + s.Players[v.Turn].Reserve
	}
	return s.Deadline
}

// The earliest outstanding decision owns the timer. Replay elapsed timers
// at their scheduled times so a restart cannot grant extra time.
func (s *state) next() (event, bool) {
	if !s.active() {
		return event{}, false
	}
	var next event
	for i, p := range s.Players {
		v := s.Game.View(i)
		if len(v.Choices) == 0 {
			continue
		}
		at, source := s.expiry(v), "timeout"
		if p.Bot || p.Away {
			at, source = s.BotAt, "bot"
		}
		if next.Source != "" && at >= next.At {
			continue
		}
		choice := automatic(v, source)
		next = event{Actor: i, At: at, Source: source, Input: Command{Type: "play", Decision: s.Decision, Choice: &choice}}
	}
	return next, next.Source != ""
}

func automatic(v sg.View, source string) int {
	if source == "bot" {
		return sg.Bot(v)
	}
	last, highest := -1, -1
	for i, a := range v.Choices {
		if v.Phase != "turn" {
			if a.Kind == "pass" {
				return i
			}
		} else if a.Kind == "discard" && a.Tile > highest {
			last, highest = i, a.Tile
		}
	}
	return last
}
