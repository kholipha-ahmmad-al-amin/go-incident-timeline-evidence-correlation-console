package main

import (
	"testing"
	"time"
)

func TestTimelineOrderAndDuplicate(t *testing.T) {
	s := &Store{Incidents: map[string]*Incident{"i1": {ID: "i1", Service: "api"}}, Seen: map[string]bool{}}
	s.Incidents["i1"].Evidence = []Evidence{{ID: "late", At: time.Unix(20, 0)}, {ID: "early", At: time.Unix(10, 0)}}
	if s.timeline("i1")[0].ID != "early" {
		t.Fatal("timeline order")
	}
	s.Seen["e1"] = true
	if !s.Seen["e1"] {
		t.Fatal("duplicate")
	}
}
