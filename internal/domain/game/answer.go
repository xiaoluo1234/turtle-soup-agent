package game

func (s *Session) RecordAnswer(user, question string, d Decision) (string, error) {
	if !s.Playing {
		return "", ErrInactive
	}
	a := map[string]string{"YES": "是。", "NO": "否。", "UNKNOWN": "无法确定。", "IRRELEVANT": "无关。", "PARTIAL": "部分正确，请拆开提问。", "INVALID": "请提出可以用是或否回答的问题。"}[d.Answer]
	if a == "" || len(d.Discover) > 0 && (d.Answer != "YES" && d.Answer != "NO") {
		return "", ErrInvalid
	}
	for _, i := range d.Discover {
		if i < 1 || i > len(s.Puzzle.Facts) {
			return "", ErrInvalid
		}
	}
	stats := s.performance(user)
	stats.Questions++
	hit := false
	for _, i := range d.Discover {
		if s.Found[i] == "" {
			s.Found[i] = user
			hit = true
		}
	}
	if hit {
		stats.Hits++
	}
	s.History = append(s.History, QA{question, a})
	return a, nil
}
