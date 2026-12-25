package wolf

import (
	"testing"
	"time"
)

func TestPrivateActionsAndVotes(t *testing.T) {
	now := time.Now()
	g := Game{Phase: Lobby}
	for _, n := range []string{"甲", "乙", "丙", "丁", "戊", "己", "庚"} {
		g.Join(n)
	}
	if g.Start(2, now) || !g.Start(1, now) {
		t.Fatal("host")
	}
	for i, role := range []string{Wolf, Wolf, Seer, Witch, Villager, Villager, Villager} {
		g.Seats[i].Role = role
	}
	if !g.Act(1, g.Turn, 0, "狼队消息", true) || g.Act(5, g.Turn, 0, "偷听", true) {
		t.Fatal("chat")
	}
	if len(g.View(2, now).Messages) != 2 || len(g.View(3, now).Messages) != 1 || g.View(3, now).Seats[0].Role != "" || g.View(1, now).Seats[1].Role != Wolf {
		t.Fatal("visibility")
	}
	if g.Act(1, g.Turn, 2, "", false) || g.Act(1, g.Turn-1, 5, "", false) {
		t.Fatal("invalid attack")
	}
	for _, id := range []int{1, 2, 3} {
		target := 5
		if id == 3 {
			target = 1
		}
		if !g.Act(id, g.Turn, target, "", false) || g.Act(id, g.Turn, target, "", false) {
			t.Fatal("duplicate")
		}
	}
	g.Advance(now)
	if g.View(4, now).Save != 5 || g.View(3, now).Save != 0 || len(g.View(3, now).Messages) != 2 || len(g.View(5, now).Messages) != 1 {
		t.Fatal("private results")
	}
	if !g.Act(4, g.Turn, -1, "", false) {
		t.Fatal("save")
	}
	g.Advance(now)
	if g.Phase != Day || g.Seats[4].Dead {
		t.Fatal("dawn")
	}
	for i := 1; i <= 7; i++ {
		g.Act(i, g.Turn, 1, "", false)
	}
	g.Advance(now.Add(3 * time.Minute))
	if !g.Seats[0].Dead || g.Phase != Night {
		t.Fatal("vote")
	}
}
func TestTimeoutAndRematch(t *testing.T) {
	for n := 1; n <= 7; n++ {
		now := time.Now()
		g := Game{Phase: Lobby}
		for i := 0; i < n; i++ {
			g.Join(string(rune('a' + i)))
		}
		if n > 1 {
			g.Leave(1)
		}
		host := g.Host
		for range 50 {
			if !g.Start(host, now) {
				t.Fatal("start")
			}
			for i := 0; i < 50 && g.Phase != End; i++ {
				now = now.Add(3 * time.Minute)
				g.Advance(now)
				for _, p := range g.Seats {
					if !p.Bot {
						g.View(p.ID, now)
					}
				}
			}
			if g.Winner == "" {
				t.Fatal("stuck")
			}
		}
	}
}
