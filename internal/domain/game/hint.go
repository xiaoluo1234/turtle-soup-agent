package game

import (
	"fmt"
)

func (s *Session) RequestHint() string {
	if !s.Playing {
		return "请先发送「开始游戏」。"
	}
	if len(s.Used) >= s.Puzzle.HintLimit {
		return "本局提示已用完。"
	}
	for _, i := range s.Puzzle.HintOrder {
		if s.Found[i] == "" && !s.Used[i] {
			s.Used[i] = true
			return fmt.Sprintf("提示 %d：%s", len(s.Used), s.Puzzle.Facts[i-1].Hint)
		}
	}
	return "已没有新的提示。"
}
