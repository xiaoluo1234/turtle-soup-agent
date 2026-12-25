package arcade

import (
	"context"
	"encoding/json"
	rng "math/rand/v2"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"turtle/internal/agent"
)

var fallbackWords = strings.Fields("热气球 长颈鹿 摩天轮 向日葵 冰淇淋 机器人 仙人掌 直升机 大熊猫 自行车 斑马线 红绿灯 羽毛球 蛋糕 雨伞 鲸鱼 萝卜 闹钟 火箭 帽子 汉堡 西瓜 企鹅 雪人 灯塔 香蕉 眼镜 鲨鱼 月亮 水母 吉他 蜗牛 风筝 蝴蝶 猫头鹰 蒲公英 望远镜 过山车 救护车 甜甜圈")

var categories = strings.Fields("动物 植物 美食 交通工具 家用电器 体育用品 自然景物 文具 乐器 建筑 日用品 玩具")

const wordPrompt = `你是你画我猜的出题人。按 category 随机选一个常见、轮廓鲜明、容易用简笔画表现的具体事物，避开 recent 中的词及近义词。适合全年龄，避免抽象概念、生僻字、品牌和人名。仅输出 JSON 对象 {"word":"题词"}，题词为 2 到 4 个简体汉字。`

func validWord(word string) bool {
	n := utf8.RuneCountInString(word)
	return n >= 2 && n <= 4 && strings.IndexFunc(word, func(c rune) bool { return !unicode.Is(unicode.Han, c) }) < 0
}

func drawWord(ctx context.Context, model agent.Model, history []string) string {
	// Limit prompt size only. Both sources must pass the full room history check.
	recent := history[max(0, len(history)-10):]
	req, err := agent.NewRequest(wordPrompt, map[string]any{
		"category": categories[rng.IntN(len(categories))], "recent": recent,
	})
	if err == nil {
		req.Temperature = 1.2
		raw, err := model.Generate(ctx, req)
		var answer struct {
			Word string `json:"word"`
		}
		if err == nil && ctx.Err() == nil && json.Unmarshal(raw, &answer) == nil && validWord(answer.Word) && !slices.Contains(history, answer.Word) {
			return answer.Word
		}
	}
	for _, i := range rng.Perm(len(fallbackWords)) {
		if word := fallbackWords[i]; !slices.Contains(history, word) {
			return word
		}
	}
	return ""
}

// Called under h.mu. Never hold the shared room lock during model I/O.
func (h *Hub) handle(r *room, p *player, a action) string {
	if msg := r.act(p, a); msg != "" {
		return msg
	}
	if a.Kind != "start" || r.Phase != "generating" {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	r.cancelWord = cancel
	round, history := r.Round, slices.Clone(r.wordHistory)
	go func() {
		defer cancel()
		word := drawWord(ctx, h.model, history)
		h.mu.Lock()
		defer h.mu.Unlock()
		if r.Round != round || r.Phase != "generating" {
			return
		}
		r.cancelWord = nil
		if word == "" {
			// An unsuccessful attempt must not consume the painter's turn.
			r.Round--
			r.reset()
			r.broadcast()
			for _, q := range r.people {
				q.send(map[string]string{"Error": "暂时没有新题，请房主重新开始"})
			}
			return
		}
		r.word = word
		r.wordHistory = append(r.wordHistory, word)
		r.Letters = utf8.RuneCountInString(word)
		r.Phase = "draw"
		r.broadcast()
	}()
	return ""
}
