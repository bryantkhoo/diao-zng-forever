package main

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"log"
	"net/http"
	"os"
	"runtime/debug"
	"strings"
	"sync"
	"time"
)

type Player struct {
	Name   string `json:"name"`
	Look   int    `json:"look"`
	Secret string `json:"-"`
}
type Command struct {
	Type, Code, Token, Name string
	Look, Seat              int
}
type request struct {
	c    Command
	peer *websocket.Conn
}
type room struct {
	Code    string
	Players [4]Player
	inbox   chan request
	clients [4]*websocket.Conn
}
type server struct {
	sync.Mutex
	rooms map[string]*room
}

func random(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b)
}
func send(p *websocket.Conn, v any) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if wsjson.Write(ctx, p, v) != nil {
		p.CloseNow()
	}
}
func (s *server) socket(w http.ResponseWriter, h *http.Request) {
	p, e := websocket.Accept(w, h, nil)
	if e != nil {
		return
	}
	defer p.CloseNow()
	var r *room
	for {
		var c Command
		if wsjson.Read(h.Context(), p, &c) != nil {
			return
		}
		if r == nil {
			s.Lock()
			if c.Type == "create" {
				code := random(5)
				for s.rooms[code] != nil {
					code = random(5)
				}
				r = &room{Code: code, inbox: make(chan request)}
				s.rooms[code] = r
				go r.run()
			} else {
				r = s.rooms[strings.ToUpper(c.Code)]
			}
			s.Unlock()
			if r == nil {
				send(p, map[string]string{"error": "Room not found"})
				continue
			}
		}
		r.inbox <- request{c, p}
	}
}
func (r *room) run() {
	for q := range r.inbox {
		c := q.c
		i := -1
		for k, p := range r.clients {
			if p == q.peer {
				i = k
			}
		}
		if i < 0 {
			if c.Token != "" {
				for k, p := range r.Players {
					if p.Secret == c.Token {
						i = k
					}
				}
			} else if strings.TrimSpace(c.Name) != "" && len(c.Name) <= 60 {
				for k := range r.Players {
					j := (k + (c.Seat & 3)) % 4
					if r.Players[j].Name == "" {
						i = j
						break
					}
				}
				if i >= 0 {
					r.Players[i] = Player{c.Name, c.Look, random(24)}
				}
			}
			if i < 0 {
				send(q.peer, map[string]string{"error": "Seat unavailable"})
				continue
			}
			if old := r.clients[i]; old != nil {
				old.CloseNow()
			}
			r.clients[i] = q.peer
		}
		for j, p := range r.clients {
			if p != nil {
				send(p, map[string]any{"code": r.Code, "players": r.Players, "you": j, "token": r.Players[j].Secret})
			}
		}
	}
}
func main() {
	s := server{rooms: make(map[string]*room)}
	http.HandleFunc("/ws", s.socket)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		info, _ := debug.ReadBuildInfo()
		for _, v := range info.Settings {
			if v.Key == "vcs.revision" {
				w.Write([]byte(v.Value))
				return
			}
		}
		w.Write([]byte("dev"))
	})
	http.Handle("/", http.FileServer(http.Dir("web/dist")))
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8097"
	}
	log.Fatal(http.ListenAndServe(addr, nil))
}
