package game

import (
	"fmt"
)

func (s *Session) SubmitSolution(user string, d Decision) (string, error) {
	if !s.Playing {
		return "", ErrInactive
	}
	if len(d.Grades) != len(s.Puzzle.Facts) || d.Causal == nil {
		return "", ErrInvalid
	}
	points := 0
	core, conflict := true, false
	for i, f := range s.Puzzle.Facts {
		grade := d.Grades[i]
		switch grade {
		case "MATCHED":
			points += 2 * f.Weight
		case "PARTIAL":
			points += f.Weight
		case "MISSING":
		case "CONTRADICTED":
			conflict = true
		default:
			return "", ErrInvalid
		}
		if f.Core && grade != "MATCHED" {
			core = false
		}
	}
	s.Attempts++
	stats := s.performance(user)
	stats.Attempts++
	stats.Best = max(stats.Best, points/2)
	result := fmt.Sprintf("还原度 %d%%。", points/2)
	switch {
	case conflict:
		return result + "未通过，推理与已知事实有冲突，请继续推演。", nil
	case !*d.Causal:
		return result + "未通过，请补全从起因到结果的因果关系。", nil
	case !core || points < 2*s.Puzzle.Pass:
		return result + "未通过，请补充关键细节后继续推演。", nil
	}
	s.Playing = false
	return result + "通关！汤底：" + s.Puzzle.Solution, nil
}
