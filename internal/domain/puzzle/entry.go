package puzzle

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// Entry contains private editorial data. Only Summary may be sent to players.
type Entry struct {
	Puzzle
	ID, Category, Difficulty string
	Published                bool
}
type Summary struct{ ID, Title, Category, Difficulty, Surface string }

func (e Entry) Summary() Summary {
	return Summary{ID: e.ID, Title: e.Title, Category: e.Category, Difficulty: e.Difficulty, Surface: e.Surface}
}

func (e *Entry) Check() error {
	e.Title = strings.TrimSpace(e.Title)
	e.Surface = strings.TrimSpace(e.Surface)
	e.Solution = strings.TrimSpace(e.Solution)
	e.Category = strings.TrimSpace(e.Category)
	if e.Title == "" || e.Surface == "" || e.Solution == "" {
		return errors.New("请填写标题、汤面和汤底")
	}
	if e.Category == "" {
		e.Category = "未分类"
	}
	if e.Difficulty == "" {
		e.Difficulty = "普通"
	}
	if e.Difficulty != "简单" && e.Difficulty != "普通" && e.Difficulty != "困难" {
		return errors.New("难度应为简单、普通或困难")
	}
	if utf8.RuneCountInString(e.Title) > 60 || utf8.RuneCountInString(e.Category) > 20 || utf8.RuneCountInString(e.Surface) > 1500 || utf8.RuneCountInString(e.Solution) > 3000 {
		return errors.New("标题、分类、汤面、汤底分别最多 60、20、1500、3000 字")
	}
	if len(e.Facts) > 20 || len(e.HintOrder) > 20 {
		return errors.New("每题最多 20 条事实与提示")
	}
	core := false
	for _, f := range e.Facts {
		if utf8.RuneCountInString(f.Text) > 300 || utf8.RuneCountInString(f.Hint) > 200 || f.Weight < 0 || f.Weight > 100 {
			return errors.New("事实最多 300 字，提示最多 200 字，权重应为 0 到 100")
		}
		if e.Published && strings.TrimSpace(f.Text) == "" {
			return errors.New("请填写每条事实")
		}
		core = core || f.Core
	}
	if !e.Published {
		return nil
	}
	if !core {
		return errors.New("至少标记一条核心事实")
	}
	if e.Validate() != nil {
		return errors.New("权重须为正数且合计 100，及格分 1–100，提示编号必须有效、不重复且对应非空提示，次数不能超过提示数")
	}
	for _, n := range e.HintOrder {
		if strings.TrimSpace(e.Facts[n-1].Hint) == "" {
			return errors.New("提示不能为空")
		}
	}
	return nil
}
