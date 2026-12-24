package intent

import (
	"strings"
)

type Kind int

const (
	Ask Kind = iota
	Start
	Hint
	Progress
	Solve
)

func Parse(text string) (Kind, string) {
	if strings.HasPrefix(text, "开始游戏") || text == "开局" {
		return Start, text
	}
	switch text {
	case "提示", "给个提示", "我要提示", "给我提示":
		return Hint, text
	case "进度", "查询进度":
		return Progress, text
	}
	for _, prefix := range []string{"我来还原", "提交答案", "还原", "我的推理是"} {
		if body, ok := strings.CutPrefix(text, prefix); ok {
			return Solve, strings.TrimLeft(body, " ，,：:")
		}
	}
	return Ask, text
}
