package arcade

import (
	"math/rand/v2"
	"slices"
	"strings"
)

type combo struct {
	kind       string
	rank, size int
}

func rank(c int) int {
	if c == 53 {
		return 14
	}
	return c / 4
}
func classify(cards []int) combo {
	n := len(cards)
	var count [15]int
	for _, c := range cards {
		count[rank(c)]++
	}
	makeHand := func(k string, r int) combo { return combo{k, r, n} }
	if n == 2 && count[13]+count[14] == 2 {
		return makeHand("王炸", 14)
	}
	var groups [5][]int
	for i, v := range count {
		groups[v] = append(groups[v], i)
	}
	for v := 1; v <= 4; v++ {
		g := groups[v]
		if len(g) == 0 {
			continue
		}
		high := g[len(g)-1]
		if n == v {
			return makeHand([]string{"", "单张", "对子", "三张", "炸弹"}[v], high)
		}
		if v <= 3 && len(g)*v == n && len(g) >= []int{0, 5, 3, 2}[v] && high < 12 && high-g[0]+1 == len(g) {
			return makeHand([]string{"", "顺子", "连对", "飞机"}[v], high)
		}
	}
	if len(groups[4]) == 1 {
		if n == 6 {
			return makeHand("四带二", groups[4][0])
		}
		if n == 8 && len(groups[2]) == 2 {
			return makeHand("四带两对", groups[4][0])
		}
	}
	for _, width := range []int{4, 5} {
		if n == 0 || n%width != 0 {
			continue
		}
		length := n / width
		if width == 5 && len(groups[2]) != length {
			continue
		}
		run := 0
		for i, v := range count {
			if v != 3 {
				run = 0
				continue
			}
			run++
			if run == length && (length == 1 || i < 12) {
				k := "三带"
				if length > 1 {
					k = "飞机带"
				}
				if width == 4 {
					return makeHand(k+"单", i)
				}
				return makeHand(k+"对", i)
			}
		}
	}
	return combo{}
}
func beats(c, last combo) bool {
	if c.kind == "" || last.kind == "王炸" {
		return false
	}
	return last.kind == "" || c.kind == "王炸" || c.kind == "炸弹" && last.kind != "炸弹" || c.kind == last.kind && c.size == last.size && c.rank > last.rank
}

// Prefer low groups and runs. A bomb is only used as a fallback.
func suggest(hand []int, last combo) []int {
	var groups [15][]int
	for _, c := range hand {
		groups[rank(c)] = append(groups[rank(c)], c)
	}
	if beats(classify(hand), last) {
		return slices.Clone(hand)
	}
	for _, v := range []int{3, 2, 1, 4} {
		for start, g := range groups {
			if len(g) < v {
				continue
			}
			var cards []int
			for i := start; i < 15 && len(groups[i]) >= v; i++ {
				cards = append(cards, groups[i][:v]...)
				if beats(classify(cards), last) {
					return cards
				}
				if v == 3 || v == 4 {
					for _, wing := range []int{1, 2} {
						candidate := slices.Clone(cards)
						need := i - start + 1
						if v == 4 {
							need = 2
						}
						for j, a := range groups {
							if j >= start && j <= i || len(a) < wing {
								continue
							}
							candidate = append(candidate, a[:wing]...)
							need--
							if need == 0 {
								if beats(classify(candidate), last) {
									return candidate
								}
								break
							}
						}
					}
				}
				if v == 4 || i >= 11 {
					break
				}
			}
		}
	}
	if len(groups[13])+len(groups[14]) == 2 && last.kind != "王炸" {
		return []int{52, 53}
	}
	return nil
}

type table struct {
	hands              [3][]int
	bottom             []int
	bid, steps, passes int
	last               combo
}

func (r *room) deal() {
	r.table = table{}
	deck := rand.Perm(54)
	for i := range 3 {
		r.hands[i] = deck[i*17 : i*17+17 : i*17+17]
		slices.Sort(r.hands[i])
		r.Counts[i] = 17
	}
	r.bottom = deck[51:]
	r.Turn = rand.IntN(3)
	r.Lord = -1
	r.Phase = "bid"
}
func (r *room) play(a action) string {
	i := r.Turn
	if r.Phase == "bid" {
		if a.Kind != "bid" || a.Bid < 0 || a.Bid > 3 || a.Bid != 0 && a.Bid <= r.bid {
			return "请选择更高的分数或不叫"
		}
		if a.Bid > 0 {
			r.Lord = i
			r.bid = a.Bid
		}
		r.log(r.Names[i] + " · " + []string{"不叫", "叫 1 分", "叫 2 分", "叫 3 分"}[a.Bid])
		r.steps++
		r.Turn = (i + 1) % 3
		if r.steps == 3 || r.bid == 3 {
			if r.Lord < 0 {
				r.log("无人叫分，重新发牌")
				r.deal()
				return ""
			}
			r.Turn = r.Lord
			r.Phase = "play"
			r.Bottom = r.bottom
			h := append(r.hands[r.Lord], r.bottom...)
			slices.Sort(h)
			r.hands[r.Lord] = h
			r.Counts[r.Lord] = 20
		}
		return ""
	}
	if a.Kind == "pass" {
		if r.last.kind == "" {
			return "请先出牌"
		}
		r.log(r.Names[i] + " · 不出")
		r.passes++
		if r.passes == 2 {
			r.last = combo{}
			r.Last = nil
			r.passes = 0
		}
	} else {
		if a.Kind != "play" || len(a.Cards) > 20 {
			return "请选择手牌"
		}
		h := slices.Clone(r.hands[i])
		for _, c := range a.Cards {
			j := slices.Index(h, c)
			if j < 0 {
				return "手牌无效"
			}
			h = slices.Delete(h, j, j+1)
		}
		c := classify(a.Cards)
		if !beats(c, r.last) {
			return "牌型不符或没有压过上家"
		}
		r.hands[i] = h
		r.Counts[i] = len(h)
		r.passes = 0
		r.Last = a.Cards
		r.last = c
		r.By = i
		var names []string
		for _, v := range a.Cards {
			names = append(names, strings.Fields("3 4 5 6 7 8 9 10 J Q K A 2 小王 大王")[rank(v)])
		}
		r.log(r.Names[i] + " · " + c.kind + " " + strings.Join(names, " "))
		if len(h) == 0 {
			r.Result = "农民获胜"
			if i == r.Lord {
				r.Result = "地主获胜"
			}
			r.Phase = "end"
			return ""
		}
	}
	r.Turn = (i + 1) % 3
	return ""
}
func (r *room) bots() {
	for (r.Phase == "bid" || r.Phase == "play") && r.Turn >= len(r.people) {
		if r.Phase == "bid" {
			bid := 0
			if r.bid == 0 {
				bid = 1
			}
			r.play(action{Kind: "bid", Bid: bid})
		} else {
			cards := suggest(r.hands[r.Turn], r.last)
			kind := "play"
			if len(cards) == 0 {
				kind = "pass"
			}
			if r.play(action{Kind: kind, Cards: cards}) != "" {
				return
			}
		}
	}
}
