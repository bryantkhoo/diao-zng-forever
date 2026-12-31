package main

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"encoding/binary"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	sg "dzf/singapore"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

type request struct {
	c    Command
	peer *client
}
type room struct {
	state
	db      store
	inbox   chan request
	clients [4]*client
}
type server struct {
	sync.Mutex
	rooms map[string]*room
	db    store
}

func random(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b)
}
func shuffle() []int {
	var b [8]byte
	rand.Read(b[:])
	return sg.Wall(int64(binary.LittleEndian.Uint64(b[:])))
}

type client struct {
	out           chan []byte
	cancel        context.CancelFunc
	replaced      bool // owned by the room
	closeReplaced func()
}

func (p *client) send(v any) {
	data, err := json.Marshal(v)
	if err != nil {
		p.cancel()
		return
	}
	select {
	case p.out <- data:
	default:
		p.cancel()
	}
}
func (p *client) fail(err error) { p.send(map[string]string{"error": err.Error()}) }

func (s *server) start(st state) *room {
	r := &room{state: st, db: s.db, inbox: make(chan request)}
	s.rooms[st.Code] = r
	go r.run()
	return r
}

func (s *server) socket(w http.ResponseWriter, h *http.Request) {
	conn, err := websocket.Accept(w, h, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()
	ctx, cancel := context.WithCancel(h.Context())
	defer cancel()
	p := &client{out: make(chan []byte, 32), cancel: cancel, closeReplaced: func() {
		conn.Close(websocket.StatusPolicyViolation, "Seat opened in another tab")
	}}
	go func() {
		defer cancel()
		for {
			select {
			case <-ctx.Done():
				return
			case data := <-p.out:
				writeCtx, stop := context.WithTimeout(ctx, 3*time.Second)
				err := conn.Write(writeCtx, websocket.MessageText, data)
				stop()
				if err != nil {
					return
				}
			}
		}
	}()
	var r *room
	defer func() {
		if r != nil {
			r.inbox <- request{Command{Type: ""}, p}
		}
	}()
	for {
		var c Command
		if wsjson.Read(ctx, conn, &c) != nil {
			return
		}
		if c.Type == "" {
			return
		}
		if r == nil {
			s.Lock()
			switch c.Type {
			case "create":
				if c.Seat >= 0 && c.Seat < 4 && c.Token == "" {
					code := random(5)
					for s.rooms[code] != nil {
						code = random(5)
					}
					st := empty(code, c.Seat)
					err := st.commit(s.db, event{Actor: c.Seat, At: time.Now().UnixMilli(), Input: guest(c), Source: "human"})
					if err != nil {
						s.Unlock()
						p.fail(err)
						continue
					}
					r = s.start(st)
					c.Token = st.Tokens[c.Seat]
				}
			case "join":
				r = s.rooms[strings.ToUpper(strings.TrimSpace(c.Code))]
			}
			s.Unlock()
			if r == nil {
				p.fail(errors.New("Room not found"))
				continue
			}
		}
		select {
		case r.inbox <- request{c, p}:
		case <-ctx.Done():
			return
		}
	}
}

func guest(c Command) Command {
	return Command{Type: c.Type, Name: c.Name, Look: c.Look, Token: random(24)}
}

func (s *state) commit(db store, e event) error {
	next := *s
	if s.Game != nil {
		data, err := json.Marshal(s.Game)
		if err != nil {
			return err
		}
		next.Game = nil
		if err := json.Unmarshal(data, &next.Game); err != nil {
			return err
		}
	}
	if err := next.apply(e); err != nil {
		return err
	}
	if err := db.append(next, e); err != nil {
		log.Print("save failed: ", err)
		return errors.New("Could not save. Please reconnect")
	}
	*s = next
	return nil
}

func (r *room) join(q request, at int64) error {
	c := q.c
	if c.Type != "create" && c.Type != "join" {
		return invalid
	}
	seat := -1
	if c.Token != "" {
		for i, t := range r.Tokens {
			if t == c.Token {
				seat = i
			}
		}
	} else if c.Type == "join" && !r.active() {
		for k := range r.Players {
			i := (k + c.Seat) & 3
			if r.Players[i].Bot {
				if err := r.commit(r.db, event{Actor: i, At: at, Input: guest(c), Source: "human"}); err != nil {
					return err
				}
				seat = i
				break
			}
		}
	}
	if seat < 0 {
		return errors.New("Seat unavailable. Check your invite or saved seat")
	}
	if old := r.clients[seat]; old != nil {
		old.replaced = true
		go old.closeReplaced()
	}
	r.clients[seat] = q.peer
	return nil
}

func (r *room) handle(q request, at int64) error {
	seat := -1
	for i, p := range r.clients {
		if q.peer == p {
			seat = i
		}
	}
	c := q.c
	if c.Type == "" {
		if seat >= 0 {
			r.clients[seat] = nil
		}
		return nil
	}
	if q.peer.replaced {
		return invalid
	}
	if seat < 0 {
		return r.join(q, at)
	}
	if c.Type == "emote" {
		if c.Look < 0 || c.Look > 3 {
			return invalid
		}
		for _, p := range r.clients {
			if p != nil {
				p.send(map[string]int{"emote": c.Look, "seat": seat})
			}
		}
		return nil
	}
	if c.Type == "join" || c.Type == "create" {
		return invalid
	}
	c.Token = ""
	e := event{Actor: seat, At: at, Input: c, Source: "human"}
	if c.Type == "deal" {
		e.Wall = shuffle()
	}
	return r.commit(r.db, e)
}

func (r *room) broadcast() {
	for i, p := range r.clients {
		if p == nil {
			continue
		}
		var game *sg.View
		if r.Game != nil {
			v := r.Game.View(i)
			if v.Phase == "end" {
				// A new guest may occupy a former bot seat after settlement.
				// Results need only the public winning tiles, never private racks.
				v.Hand = []int{}
			}
			game = &v
		}
		p.send(struct {
			Table
			You   int      `json:"you"`
			Token string   `json:"token"`
			Now   int64    `json:"now"`
			Game  *sg.View `json:"game"`
		}{r.Table, i, r.Tokens[i], time.Now().UnixMilli(), game})
	}
}

func (r *room) run() {
roomLoop:
	for {
		e, ok := r.next()
		var alarm <-chan time.Time
		if ok {
			wait := time.Until(time.UnixMilli(e.At))
			if wait <= 0 {
				if err := r.commit(r.db, e); err != nil {
					log.Print(err)
					time.Sleep(time.Second)
					continue
				}
				r.broadcast()
				continue
			}
			alarm = time.After(wait)
		}
		select {
		case <-alarm:
			continue
		case q := <-r.inbox:
			now := time.Now().UnixMilli()
			for ok && now >= e.At {
				if err := r.commit(r.db, e); err != nil {
					q.peer.fail(err)
					continue roomLoop
				}
				r.broadcast()
				e, ok = r.next()
			}
			if err := r.handle(q, now); err != nil {
				q.peer.fail(err)
			} else if q.c.Type != "" && q.c.Type != "emote" {
				r.broadcast()
			}
		}
	}
}

func main() {
	ctx := context.Background()
	db, err := open(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.pool.Close()
	saved, err := db.restore(ctx)
	if err != nil {
		log.Fatal(err)
	}
	s := server{rooms: make(map[string]*room), db: db}
	for _, st := range saved {
		s.start(st)
	}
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
	log.Print("Listening on ", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
