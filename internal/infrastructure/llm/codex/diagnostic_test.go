package codex

import "testing"

func TestDiagnosticEvents(t *testing.T) {
	var events eventDiagnostics
	events.Write([]byte("{\"type\":\"item.completed\",\"text\":\"401 unauthorized\"}\n"))
	if events.category != "" {
		t.Fatal("classified model output")
	}
	events.Write([]byte("{\"type\":\"error\",\"message\":\"connection re"))
	events.Write([]byte("set\"}\n"))
	if events.category != "network" {
		t.Fatal(events.category)
	}
	events.Write([]byte("{\"type\":\"turn.failed\",\"error\":{\"message\":\"429 too many requests\"}}\n"))
	if events.category != "quota" {
		t.Fatal(events.category)
	}
}
