package main

import (
	"context"
	"slices"
	"sync"
)

type memory struct {
	mu   sync.Mutex
	next int
	ads  map[int]Ad
}

func newMemory() *memory { return &memory{ads: make(map[int]Ad)} }

func (s *memory) Insert(_ context.Context, ad Ad) (Ad, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next++
	ad.ID = s.next
	s.ads[ad.ID] = ad
	return ad, nil
}

func (s *memory) List(_ context.Context) ([]Ad, error) {
	// Release the lock before sorting or sending the HTTP response.
	s.mu.Lock()
	ads := make([]Ad, 0, len(s.ads))
	for _, ad := range s.ads {
		ads = append(ads, ad)
	}
	s.mu.Unlock()
	slices.SortFunc(ads, func(a, b Ad) int { return a.ID - b.ID })
	return ads, nil
}

func (s *memory) Read(_ context.Context, id int) (Ad, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	ad, ok := s.ads[id]
	if !ok {
		return Ad{}, errMissing
	}
	return ad, nil
}

func (s *memory) Delete(_ context.Context, id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.ads[id]; !ok {
		return errMissing
	}
	delete(s.ads, id)
	return nil
}
