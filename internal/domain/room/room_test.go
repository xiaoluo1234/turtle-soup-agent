package room

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestQuestionReferences(t *testing.T) {
	r := New("123456")
	host, _ := r.Join("甲")
	if err := r.Begin(host, "title", "surface", 1); err != nil {
		t.Fatal(err)
	}
	first := r.Add("ask", "甲", "问题")
	for range 101 {
		r.Add("chat", "乙", "讨论")
	}
	r.Reply("error", "超时", first)
	if e := r.Events[len(r.Events)-1]; e.QuestionNo != 1 || e.ReplyTo != "甲" {
		t.Fatalf("lost reference: %+v", e)
	}
	r.Add("solve", "甲", "还原")
	second := r.Add("ask", "乙", "问题")
	r.Add("chat", "甲", "讨论")
	r.Reply("answer", "是", second)
	if e := r.Events[len(r.Events)-1]; e.QuestionNo != 2 || e.ReplyTo != "乙" {
		t.Fatalf("wrong reply: %+v", e)
	}
	r.Phase = "finished"
	if err := r.Begin(host, "next", "surface", 1); err != nil {
		t.Fatal(err)
	}
	if r.Add("ask", "乙", "问题").QuestionNo != 1 {
		t.Fatal("number not reset")
	}
}

func TestSeatsAndRounds(t *testing.T) {
	r := New("123456")
	host, _ := r.Join("甲")
	guest, _ := r.Join("乙")
	if _, err := r.Join(" 乙 "); err == nil {
		t.Fatal("duplicate")
	}
	if r.Begin("unknown", "x", "y", 3) == nil {
		t.Fatal("unknown player started")
	}
	if err := r.Begin(guest, "x", "y", 3); err != nil {
		t.Fatal(err)
	}
	if r.Begin(host, "x", "y", 3) == nil {
		t.Fatal("started twice")
	}
	first := r.Group
	r.Clues = append(r.Clues, Clue{Question: "问题", Name: "甲"})
	for range 101 {
		r.Add("chat", "乙", "消息")
	}
	if len(r.Events) != 101 || len(r.Clues) != 1 {
		t.Fatal("chat retention affected clues")
	}
	r.SetOnline(host, false)
	now := time.Now()
	r.Expire(now.Add(time.Minute))
	if r.Host != host {
		t.Fatal("seat released too early")
	}
	r.Expire(now.Add(2 * time.Minute))
	if r.Host != guest {
		t.Fatal("no host transfer")
	}
	r.Phase = "finished"
	if r.Begin(guest, "next", "new", 3) != nil || r.Group == first || len(r.Events) != 0 || len(r.Clues) != 0 || r.Round != 2 {
		t.Fatal("replay")
	}
	b, _ := json.Marshal(r.View)
	if strings.Contains(string(b), r.Group) {
		t.Fatal("private key in snapshot")
	}
}

func TestSharedSelection(t *testing.T) {
	r := New("123456")
	host, _ := r.Join("甲")
	guest, _ := r.Join("乙")
	if r.Recommend("unknown", "a") == nil {
		t.Fatal("outsider recommended a puzzle")
	}
	r.Recommend(guest, "a")
	r.Recommend(guest, "b")
	if len(r.Recommendations) != 1 || r.Recommendations[guest] != "b" {
		t.Fatal("recommendation should be replaced")
	}
	r.Recommend(guest, "")
	if len(r.Recommendations) != 0 {
		t.Fatal("withdraw failed")
	}
	r.Recommend(host, "a")
	if err := r.Begin(guest, "title", "surface", 1); err != nil || len(r.Recommendations) != 0 {
		t.Fatal("guest start should clear recommendations", err)
	}
	if r.Recommend(host, "a") == nil || r.Begin(host, "other", "surface", 1) == nil {
		t.Fatal("active round must not be interrupted")
	}
	r.Phase = "finished"
	if r.Recommend(guest, "c") != nil || r.Begin(guest, "next", "surface", 1) != nil {
		t.Fatal("guest replay failed")
	}
	r.Phase = "finished"
	r.Recommend(guest, "c")
	r.Leave(guest)
	if len(r.Recommendations) != 0 {
		t.Fatal("departed guest left a recommendation")
	}
}
