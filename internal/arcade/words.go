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

// Word banks and generation instructions stay private.
type drawLevel struct {
	Name, Topic            string
	Guess, Artist          int
	minLetters, maxLetters int
	instruction            string
	categories, fallback   []string
}

var drawLevels = []drawLevel{
	{
		Name: "简单", Topic: "常见事物", Guess: 2, Artist: 1, minLetters: 2, maxLetters: 4,
		instruction: "选一个 2 到 4 字、轮廓鲜明、简笔画容易表达的常见具体事物。",
		categories:  strings.Fields("动物 植物 美食 交通工具 家用电器 体育用品 自然景物 文具 乐器 建筑 日用品 玩具"),
		fallback:    strings.Fields("热气球 长颈鹿 摩天轮 向日葵 冰淇淋 机器人 仙人掌 直升机 大熊猫 自行车 斑马线 红绿灯 羽毛球 蛋糕 雨伞 鲸鱼 萝卜 闹钟 火箭 帽子 汉堡 西瓜 企鹅 雪人 灯塔 香蕉 眼镜 鲨鱼 月亮 水母 吉他 蜗牛 风筝 蝴蝶 猫头鹰 蒲公英 望远镜 过山车 救护车 甜甜圈"),
	},
	{
		Name: "普通", Topic: "动作场景", Guess: 4, Artist: 2, minLetters: 3, maxLetters: 5,
		instruction: "选一个 3 到 5 字的常见动作短语，须包含动作和对象，能画出人物与物体的互动。不要单个物品或成语。",
		categories:  strings.Fields("家务劳动 体育运动 校园生活 户外活动 休闲娱乐 节日活动 烹饪 日常起居"),
		fallback:    strings.Fields("放风筝 堆雪人 打篮球 踢足球 吹泡泡 拔萝卜 洗衣服 跳皮筋 过马路 擦玻璃 打乒乓球 骑自行车 打羽毛球 吹蜡烛 包饺子 切西瓜 挤牙膏 扫落叶 踩高跷 划龙舟 放鞭炮 搭积木 晒衣服 做蛋糕 打雪仗 弹钢琴 擦黑板 抓蝴蝶 爬楼梯 看电影 撑雨伞 叠被子 滑滑梯 吹气球 摘苹果 挂灯笼 拍皮球 剪指甲 放烟花 打电话"),
	},
	{
		Name: "困难", Topic: "四字成语", Guess: 6, Artist: 3, minLetters: 4, maxLetters: 4,
		instruction: "严格选择一个家喻户晓的四字成语，有可用图画表现的典故或场景，需要通过多个元素的关系来猜。禁止普通名词和自由组合的短语。",
		categories:  strings.Fields("动物寓言 人物典故 自然景象 生活智慧 神话故事 动作神态"),
		fallback:    strings.Fields("画蛇添足 守株待兔 掩耳盗铃 井底之蛙 对牛弹琴 狐假虎威 盲人摸象 刻舟求剑 拔苗助长 亡羊补牢 叶公好龙 鸡飞狗跳 杯弓蛇影 画龙点睛 马到成功 一箭双雕 狼吞虎咽 鱼跃龙门 指鹿为马 水滴石穿 愚公移山 雪中送炭 火上浇油 悬梁刺股 望梅止渴 东张西望 大海捞针 自相矛盾 鹤立鸡群 如鱼得水 笨鸟先飞 眉开眼笑 破釜沉舟 闻鸡起舞 走马观花 手舞足蹈 纸上谈兵 一手遮天 三头六臂 七上八下"),
	},
}

const wordPrompt = `你是你画我猜的出题人。按 category 随机出题，避开 recent 中的词及近义词。适合全年龄，避免生僻字、品牌和人名。仅输出 JSON 对象 {"word":"题词"}，题词只用简体汉字。`

func (level drawLevel) validWord(word string) bool {
	n := utf8.RuneCountInString(word)
	return n >= level.minLetters && n <= level.maxLetters && strings.IndexFunc(word, func(c rune) bool { return !unicode.Is(unicode.Han, c) }) < 0
}

func (level drawLevel) drawWord(ctx context.Context, model agent.Model, history []string) string {
	// Limit prompt size only. Both sources must pass the full room history check.
	recent := history[max(0, len(history)-10):]
	req, err := agent.NewRequest(wordPrompt+level.instruction, map[string]any{
		"category": level.categories[rng.IntN(len(level.categories))], "recent": recent,
	})
	if err == nil {
		req.Temperature = 1.2
		raw, err := model.Generate(ctx, req)
		var answer struct {
			Word string `json:"word"`
		}
		if err == nil && ctx.Err() == nil && json.Unmarshal(raw, &answer) == nil && level.validWord(answer.Word) && !slices.Contains(history, answer.Word) {
			return answer.Word
		}
	}
	for _, i := range rng.Perm(len(level.fallback)) {
		if word := level.fallback[i]; !slices.Contains(history, word) {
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
	if a.Kind != "choose" || r.Phase != "generating" {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	r.cancelWord = cancel
	round, level, history := r.Round, r.Level, slices.Clone(r.wordHistory)
	go func() {
		defer cancel()
		word := level.drawWord(ctx, h.model, history)
		h.mu.Lock()
		defer h.mu.Unlock()
		if r.Round != round || r.Phase != "generating" {
			return
		}
		r.cancelWord = nil
		if word == "" {
			r.Phase = "choosing"
			r.Level = nil
			r.Levels = drawLevels
			r.broadcast()
			for _, q := range r.people {
				q.send(map[string]string{"Error": "该难度暂时没有新题，请画师重试或换个难度"})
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
