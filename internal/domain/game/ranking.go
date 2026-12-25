package game

import "sort"

type Performance struct {
	Questions, Hits, Attempts, Best int
}

func (s *Session) performance(user string) *Performance {
	if s.Stats == nil {
		s.Stats = make(map[string]*Performance)
	}
	if s.Stats[user] == nil {
		s.Stats[user] = &Performance{}
	}
	return s.Stats[user]
}

type Standing struct {
	ID string
	Performance
	Rank, Value, Precision, Total int
}

// Ranking is public only after a win. Value is the share of the puzzle's
// 100 fact points first discovered by this player. Each question hits at most once.
func (s *Session) Ranking() []Standing {
	if s.Playing || s.Attempts == 0 {
		return nil
	}
	values := make(map[string]int)
	for i, user := range s.Found {
		values[user] += s.Puzzle.Facts[i-1].Weight
	}
	rows := make([]Standing, 0, len(s.Stats))
	for user, stats := range s.Stats {
		row := Standing{ID: user, Performance: *stats, Value: values[user]}
		if stats.Questions > 0 {
			row.Precision = (100*stats.Hits + stats.Questions/2) / stats.Questions
		}
		// Round the weighted total once, using the displayed percentages.
		row.Total = (2*row.Value + 2*row.Best + row.Precision + 2) / 5
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Total == rows[j].Total {
			return rows[i].ID < rows[j].ID
		}
		return rows[i].Total > rows[j].Total
	})
	for i := range rows {
		rows[i].Rank = i + 1
		if i > 0 && rows[i].Total == rows[i-1].Total {
			rows[i].Rank = rows[i-1].Rank
		}
	}
	return rows
}
