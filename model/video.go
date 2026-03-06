package model

import "sync"

type VideoStatus string

const (
	StatusUploaded    VideoStatus = "uploaded"
	StatusTranscoding VideoStatus = "transcoding"
	StatusCompleted   VideoStatus = "completed"
	StatusFailed      VideoStatus = "failed"
)

type SSEEvent struct {
	Stage   string `json:"stage"`
	Quality string `json:"quality,omitempty"`
	Overall int    `json:"overall"`
	Error   string `json:"error,omitempty"`
}

type Video struct {
	ID       string
	Filename string
	Status   VideoStatus
}

// VideoStore holds in-memory video records and SSE subscribers
type VideoStore struct {
	mu          sync.RWMutex
	videos      map[string]*Video
	subscribers map[string][]chan SSEEvent
}

func NewVideoStore() *VideoStore {
	return &VideoStore{
		videos:      make(map[string]*Video),
		subscribers: make(map[string][]chan SSEEvent),
	}
}

func (s *VideoStore) Save(v *Video) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.videos[v.ID] = v
}

func (s *VideoStore) Get(id string) (*Video, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.videos[id]
	return v, ok
}

func (s *VideoStore) Subscribe(id string) chan SSEEvent {
	s.mu.Lock()
	defer s.mu.Unlock()
	ch := make(chan SSEEvent, 16)
	s.subscribers[id] = append(s.subscribers[id], ch)
	return ch
}

func (s *VideoStore) Unsubscribe(id string, ch chan SSEEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	subs := s.subscribers[id]
	for i, sub := range subs {
		if sub == ch {
			s.subscribers[id] = append(subs[:i], subs[i+1:]...)
			close(ch)
			break
		}
	}
}

func (s *VideoStore) Publish(id string, event SSEEvent) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, ch := range s.subscribers[id] {
		select {
		case ch <- event:
		default:
		}
	}
}
