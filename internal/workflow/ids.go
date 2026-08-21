package workflow

import (
	"fmt"
	"sync"
)

type IDSource struct {
	mu   sync.Mutex
	next int
}

func NewIDSource() *IDSource {
	return &IDSource{next: 1000}
}

func (s *IDSource) Next(station string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	return fmt.Sprintf("%s-%04d", CompactStation(station), s.next)
}

func CompactStation(value string) string {
	result := make([]rune, 0, len(value))
	for _, part := range value {
		if (part >= 'a' && part <= 'z') || (part >= 'A' && part <= 'Z') || (part >= '0' && part <= '9') {
			result = append(result, part)
		}
	}
	if len(result) == 0 {
		return "station"
	}
	return string(result)
}
