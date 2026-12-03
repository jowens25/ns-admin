package lib

import (
	"context"
	"strings"
	"sync"
	"time"
)

type entry struct {
	raw string
	ts  time.Time
}

type Status struct {
	mu sync.RWMutex
	// prefix - {string:qqwerqwerty, ts:23:23:23}
	statusStrings map[string]entry
}

func (s *Status) Get(string_prefix string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, ok := s.statusStrings[string_prefix]
	return raw.raw, ok
}

func (s *Status) Set(string_prefix string, raw string) {
	s.mu.Lock()
	s.statusStrings[string_prefix] = entry{raw: raw, ts: time.Now()}
	s.mu.Unlock()
}

// starts with $ST,n
func (s *Status) StoreCanStringType(line string) {
	prefix := line[0:5]
	s.Set(prefix, line)
}

// starts with $GPNVS,n or
func (s *Status) StoreStatusStringType(line string) {
	fields := strings.Split(line, ",")
	prefix := fields[0] + "," + fields[1]
	s.Set(prefix, line)
}

func (s *Status) ClearStringsEvery2(ctx context.Context) {

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {

		case <-ctx.Done():
			return

		case now := <-ticker.C:
			cutoff := now.Add(-2 * time.Second)
			s.mu.Lock()
			for k, e := range s.statusStrings {

				if e.ts.Before(cutoff) {

					delete(s.statusStrings, k)

				}

			}
			s.mu.Unlock()

		}
	}

}
