package puzzle

import (
	"errors"
)

type Fact struct {
	Text, Hint string
	Weight     int
	Core       bool
}

type Puzzle struct {
	Title, Surface, Solution string
	Facts                    []Fact
	HintOrder                []int
	HintLimit, Pass          int
}

var ErrInvalid = errors.New("题目或判定格式不合法")

func (p Puzzle) Validate() error {
	sum := 0
	if p.Title == "" || p.Surface == "" || p.Solution == "" || p.Pass < 1 || p.Pass > 100 || p.HintLimit < 0 || p.HintLimit > len(p.HintOrder) {
		return ErrInvalid
	}
	for _, f := range p.Facts {
		if f.Weight < 1 || f.Text == "" {
			return ErrInvalid
		}
		sum += f.Weight
	}
	seen := map[int]bool{}
	for _, i := range p.HintOrder {
		if i < 1 || i > len(p.Facts) || seen[i] || p.Facts[i-1].Hint == "" {
			return ErrInvalid
		}
		seen[i] = true
	}
	if sum != 100 {
		return ErrInvalid
	}
	return nil
}
