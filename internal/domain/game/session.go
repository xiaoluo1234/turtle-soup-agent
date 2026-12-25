package game

import (
	"errors"
	"fmt"

	"turtle/internal/domain/puzzle"
)

type QA struct{ Question, Answer string }
type Session struct {
	Playing  bool
	Puzzle   puzzle.Puzzle
	Players  map[string]bool
	Found    map[int]string
	Used     map[int]bool
	History  []QA
	Attempts int
	Stats    map[string]*Performance
}

type Decision struct {
	Answer   string
	Discover []int
	Grades   []string
	Causal   *bool
}

var ErrInvalid = errors.New("无效判定")
var ErrInactive = errors.New("对局尚未开始")

func (s *Session) Start(p puzzle.Puzzle, user string) (string, error) {
	if !s.Playing {
		if err := p.Validate(); err != nil {
			return "", err
		}
		*s = Session{Playing: true, Puzzle: p, Players: map[string]bool{}, Found: map[int]string{}, Used: map[int]bool{}}
	}
	s.Join(user)
	return fmt.Sprintf("《%s》%s\n直接提问，或发送「提示」「进度」「我来还原 + 推理」。", s.Puzzle.Title, s.Puzzle.Surface), nil
}

func (s *Session) Join(user string) bool {
	if !s.Playing {
		return false
	}
	s.Players[user] = true
	return true
}

func (s *Session) Progress() string {
	return fmt.Sprintf("玩家 %d 人，已问 %d 次，已用提示 %d/%d，尝试还原 %d 次。", len(s.Players), len(s.History), len(s.Used), s.Puzzle.HintLimit, s.Attempts)
}

func (s *Session) Previous(question string) (string, bool) {
	for _, q := range s.History {
		if q.Question == question {
			return q.Answer, true
		}
	}
	return "", false
}
