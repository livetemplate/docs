package remountboard

import (
	"slices"
	"sync"
)

// statuses are the only values the admin form can set, so the public demo
// takes no free text.
var statuses = []string{"up", "degraded", "down"}

// boards maps each board to its services, in display order.
var boards = map[string][]string{
	"ops": {"api", "worker"},
	"web": {"site", "cdn"},
}

// boardOf returns the board that shows service, or "" for an unknown one.
func boardOf(service string) string {
	for board, services := range boards {
		if slices.Contains(services, service) {
			return board
		}
	}
	return ""
}

// >>> region:store
// store holds the status of each service. It stands for data that changes
// outside livetemplate, such as a database row that another program edits.
type store struct {
	mu     sync.RWMutex
	status map[string]string
}

func newStore() *store {
	s := &store{status: map[string]string{}}
	for _, services := range boards {
		for _, svc := range services {
			s.status[svc] = "up"
		}
	}
	return s
}

func (s *store) set(service, status string) {
	s.mu.Lock()
	s.status[service] = status
	s.mu.Unlock()
}

func (s *store) board(board string) []Service {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []Service
	for _, svc := range boards[board] {
		out = append(out, Service{Name: svc, Status: s.status[svc]})
	}
	return out
}

// <<< region:store
