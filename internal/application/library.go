package application

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"turtle/internal/domain/puzzle"
)

type Catalog struct {
	Version int64
	Items   []puzzle.Entry
}
type LibraryStore interface {
	OpenLibrary(context.Context, Catalog) (Catalog, error)
	SaveLibrary(context.Context, Catalog) error
}
type Library struct {
	mu    sync.RWMutex
	write sync.Mutex
	data  Catalog
	store LibraryStore
}

func OpenLibrary(ctx context.Context, seeds []puzzle.Puzzle, store LibraryStore) (*Library, error) {
	l := &Library{store: store}
	for i, p := range seeds {
		l.data.Items = append(l.data.Items, puzzle.Entry{Puzzle: p, ID: fmt.Sprintf("seed-%d", i+1), Published: true, Category: "经典", Difficulty: "普通"})
	}
	if store != nil {
		var err error
		l.data, err = store.OpenLibrary(ctx, l.data)
		if err != nil {
			return nil, err
		}
	}
	return l, nil
}

// Snapshots are immutable. A game already in progress keeps its original puzzle.
func (l *Library) Snapshot() Catalog { l.mu.RLock(); defer l.mu.RUnlock(); return l.data }
func (l *Library) Published() []puzzle.Entry {
	var list []puzzle.Entry
	for _, e := range l.Snapshot().Items {
		if e.Published {
			list = append(list, e)
		}
	}
	return list
}
func (l *Library) Persistent() bool { return l.store != nil }

type Edit struct {
	Version int64
	Items   []puzzle.Entry
	Delete  string
}

func (l *Library) Apply(ctx context.Context, op Edit) error {
	l.write.Lock()
	defer l.write.Unlock()
	cur := l.Snapshot()
	if op.Version != cur.Version {
		return errors.New("题库已更新，请刷新后重新编辑")
	}
	next := Catalog{Version: cur.Version + 1, Items: slices.Clone(cur.Items)}
	find := func(id string) int {
		return slices.IndexFunc(next.Items, func(e puzzle.Entry) bool { return e.ID == id })
	}
	if op.Delete != "" {
		i := find(op.Delete)
		if i < 0 || len(op.Items) != 0 {
			return errors.New("无法删除该题")
		}
		if next.Items[i].Published {
			return errors.New("请先下架再删除")
		}
		next.Items = slices.Delete(next.Items, i, i+1)
	} else {
		if len(op.Items) == 0 || len(op.Items) > 500 {
			return errors.New("请选择 1 至 500 道题")
		}
		for i, e := range op.Items {
			if len(op.Items) > 1 && (e.ID != "" || e.Published) {
				return errors.New("批量导入仅允许新增草稿")
			}
			if err := e.Check(); err != nil {
				return fmt.Errorf("第 %d 题：%w", i+1, err)
			}
			if e.ID == "" {
				if e.Published {
					return errors.New("新题请先保存为草稿")
				}
				e.ID = rand.Text()
				next.Items = append(next.Items, e)
			} else {
				j := find(e.ID)
				if j < 0 {
					return errors.New("题目不存在")
				}
				next.Items[j] = e
			}
		}
	}
	titles := map[string]bool{}
	for _, e := range next.Items {
		k := strings.ToLower(e.Title)
		if titles[k] {
			return errors.New("存在同名题目，请修改标题后再保存")
		}
		titles[k] = true
	}
	if len(next.Items) > 500 {
		return errors.New("题库最多保存 500 道题")
	}
	if l.store != nil {
		if err := l.store.SaveLibrary(ctx, next); err != nil {
			return errors.New("题库写入失败或版本冲突，请刷新后再试")
		}
	}
	l.mu.Lock()
	l.data = next
	l.mu.Unlock()
	return nil
}
