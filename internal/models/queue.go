package models

import (
	"sync"

	"github.com/gammazero/deque"
)

const maxQueueSize = 50

type MessageQueue struct {
	mu sync.Mutex
	q  deque.Deque[Message]
}

func (f *MessageQueue) Push(msg Message) {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.q.Len() >= maxQueueSize {
		f.q.PopFront()
	}
	f.q.PushBack(msg)
}

func (f *MessageQueue) Items() []Message {
	f.mu.Lock()
	defer f.mu.Unlock()

	count := f.q.Len()
	items := make([]Message, count)
	for i := 0; i < count; i++ {
		items[i] = f.q.At(i)
	}
	return items
}
