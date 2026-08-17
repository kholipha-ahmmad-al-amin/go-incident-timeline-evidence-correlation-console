package main

import (
	"encoding/json"
	"net/http"
	"sort"
	"sync"
	"time"
)

type Evidence struct {
	ID       string
	Kind     string
	At       time.Time
	Severity int
}
type Incident struct {
	ID       string
	Service  string
	Status   string
	Evidence []Evidence
}
type Store struct {
	sync.RWMutex
	Incidents map[string]*Incident
	Seen      map[string]bool
}

func (s *Store) timeline(id string) []Evidence {
	s.RLock()
	defer s.RUnlock()
	x := append([]Evidence{}, s.Incidents[id].Evidence...)
	sort.Slice(x, func(i, j int) bool { return x[i].At.Before(x[j].At) })
	return x
}
func main() {
	s := &Store{Incidents: map[string]*Incident{}, Seen: map[string]bool{}}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"status": "ok", "lan_ready": true})
	})
	mux.HandleFunc("/api/incidents", func(w http.ResponseWriter, r *http.Request) {
		var p struct{ ID, Service string }
		if json.NewDecoder(r.Body).Decode(&p) != nil || p.ID == "" || p.Service == "" {
			http.Error(w, "id and service required", 400)
			return
		}
		s.Lock()
		s.Incidents[p.ID] = &Incident{ID: p.ID, Service: p.Service, Status: "OPEN"}
		s.Unlock()
		json.NewEncoder(w).Encode(s.Incidents[p.ID])
	})
	mux.HandleFunc("/api/evidence", func(w http.ResponseWriter, r *http.Request) {
		var p struct {
			Incident, ID, Kind string
			Severity           int
		}
		json.NewDecoder(r.Body).Decode(&p)
		s.Lock()
		defer s.Unlock()
		if s.Seen[p.ID] {
			json.NewEncoder(w).Encode(map[string]bool{"duplicate": true})
			return
		}
		s.Seen[p.ID] = true
		s.Incidents[p.Incident].Evidence = append(s.Incidents[p.Incident].Evidence, Evidence{p.ID, p.Kind, time.Now().UTC(), p.Severity})
		json.NewEncoder(w).Encode(map[string]bool{"accepted": true})
	})
	http.ListenAndServe("0.0.0.0:8730", mux)
}
