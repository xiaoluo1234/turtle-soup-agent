package main

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	_ "github.com/jackc/pgx/v5/stdlib"
	"hash/fnv"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Store struct {
	db          *sql.DB
	games, seen sync.Map
}

func (s *Store) init(ctx context.Context) error {
	if s.db == nil {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS soup_games(gid text PRIMARY KEY, state jsonb NOT NULL);
 CREATE TABLE IF NOT EXISTS soup_messages(gid text, mid text, reply text NOT NULL, PRIMARY KEY(gid,mid));`)
	return err
}
func (s *Store) load(ctx context.Context, m Message) (Game, string, error) {
	var state []byte
	var reply string
	var g Game
	if s.db == nil {
		if v, ok := s.seen.Load([2]string{m.Group, m.ID}); ok {
			return g, v.(string), nil
		}
		if v, ok := s.games.Load(m.Group); ok {
			state = v.([]byte)
		}
	} else {
		err := s.db.QueryRowContext(ctx, "SELECT reply FROM soup_messages WHERE gid=$1 AND mid=$2", m.Group, m.ID).Scan(&reply)
		if !errors.Is(err, sql.ErrNoRows) {
			return g, reply, err
		}
		err = s.db.QueryRowContext(ctx, "SELECT state FROM soup_games WHERE gid=$1", m.Group).Scan(&state)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return g, "", err
		}
	}
	if len(state) > 0 {
		if err := json.Unmarshal(state, &g); err != nil {
			return g, "", err
		}
	}
	return g, "", nil
}
func (s *Store) save(ctx context.Context, t *Turn) error {
	data, err := json.Marshal(t.Game)
	if err != nil {
		return err
	}
	m := t.Msg
	if s.db == nil {
		s.games.Store(m.Group, data)
		s.seen.Store([2]string{m.Group, m.ID}, t.Reply)
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "INSERT INTO soup_messages VALUES($1,$2,$3)", m.Group, m.ID, t.Reply); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO soup_games VALUES($1,$2) ON CONFLICT(gid) DO UPDATE SET state=excluded.state", m.Group, data); err != nil {
		return err
	}
	return tx.Commit()
}

type Result struct {
	Reply     string
	Duplicate bool
	err       error
}
type job struct {
	ctx context.Context
	m   Message
	out chan Result
}
type Server struct {
	play   Play
	store  *Store
	queues [32]chan job
	token  string
}

func start(ctx context.Context, p Play, s *Store, token string) *Server {
	a := &Server{play: p, store: s, token: token}
	for i := range a.queues {
		q := make(chan job, 32)
		a.queues[i] = q
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case j := <-q:
					j.out <- a.run(j.ctx, j.m)
				}
			}
		}()
	}
	return a
}
func (a *Server) run(ctx context.Context, m Message) Result {
	if ctx.Err() != nil {
		return Result{err: ctx.Err()}
	}
	g, reply, err := a.store.load(ctx, m)
	if err != nil || reply != "" {
		return Result{Duplicate: reply != "", err: err}
	}
	t, err := a.play(ctx, &Turn{Game: &g, Msg: m})
	if err != nil {
		return Result{err: err}
	}
	if err = a.store.save(ctx, t); err != nil {
		return Result{err: err}
	}
	return Result{Reply: t.Reply}
}
func (a *Server) handle(ctx context.Context, m Message) Result {
	if !m.Mentioned {
		return Result{}
	}
	m.Text = strings.TrimSpace(m.Text)
	if m.ID == "" || m.Group == "" || m.User == "" || len(m.Text) > 4096 || m.Text == "" {
		return Result{err: invalid}
	}
	h := fnv.New32a()
	h.Write([]byte(m.Group))
	j := job{ctx, m, make(chan Result, 1)}
	select {
	case a.queues[h.Sum32()%uint32(len(a.queues))] <- j:
	default:
		return Result{err: errors.New("队列已满")}
	}
	select {
	case r := <-j.out:
		return r
	case <-ctx.Done():
		return Result{err: ctx.Err()}
	}
}
func (a *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" || r.URL.Path != "/message" {
		http.NotFound(w, r)
		return
	}
	if a.token == "" || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+a.token)) != 1 {
		w.WriteHeader(401)
		return
	}
	var m Message
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384)).Decode(&m) != nil {
		w.WriteHeader(400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
	defer cancel()
	result := a.handle(ctx, m)
	if result.err != nil {
		http.Error(w, "处理失败，请稍后重试", 503)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
