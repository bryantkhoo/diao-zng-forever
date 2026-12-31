package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const version = "sg-0.2"

type store struct{ pool *pgxpool.Pool }

func open(ctx context.Context, url string) (store, error) {
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		return store{}, err
	}
	_, err = db.Exec(ctx, `CREATE TABLE IF NOT EXISTS dzf_actions (
 code text NOT NULL, seq bigint NOT NULL, rules text NOT NULL,
 action jsonb NOT NULL, snapshot jsonb, PRIMARY KEY(code,seq))`)
	if err != nil {
		db.Close()
		return store{}, err
	}
	return store{db}, nil
}

func (db store) append(s state, e event) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var snap any
	if s.Seq == 1 || s.Seq%20 == 0 || e.Input.Type == "deal" || s.Deadline == 0 {
		snap = s
	}
	_, err := db.pool.Exec(ctx, `INSERT INTO dzf_actions(code,seq,rules,action,snapshot) VALUES($1,$2,$3,$4,$5)`, s.Code, s.Seq, version, e, snap)
	return err
}

func (db store) restore(ctx context.Context) (map[string]state, error) {
	rows, err := db.pool.Query(ctx, `WITH latest AS (
 SELECT code,max(seq) AS start FROM dzf_actions WHERE snapshot IS NOT NULL GROUP BY code)
 SELECT code,seq,rules,action,snapshot FROM dzf_actions JOIN latest USING(code)
 WHERE seq>=start ORDER BY code,seq`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	rooms := map[string]state{}
	for rows.Next() {
		var code, rules string
		var seq int
		var a, snap []byte
		if err := rows.Scan(&code, &seq, &rules, &a, &snap); err != nil {
			return nil, err
		}
		if rules != version {
			return nil, fmt.Errorf("unsupported rules %s", rules)
		}
		s := rooms[code]
		if len(snap) > 0 {
			if err := json.Unmarshal(snap, &s); err != nil {
				return nil, err
			}
		} else {
			var e event
			if err := json.Unmarshal(a, &e); err != nil {
				return nil, err
			}
			if err := s.apply(e); err != nil {
				return nil, fmt.Errorf("replay %d: %w", seq, err)
			}
		}
		if s.Seq != seq || s.Code != code {
			return nil, fmt.Errorf("inconsistent room at %d", seq)
		}
		rooms[code] = s
	}
	return rooms, rows.Err()
}
