package mygo

import "sync"

type listeners[F any] struct {
	mu   sync.Mutex
	next uint64
	list []listener[F]
}

type listener[F any] struct {
	id   uint64
	fn   F
	once bool
}

// add registers fn and returns a function that removes it again.
func (l *listeners[F]) add(fn F, once bool) func() {
	l.mu.Lock()
	l.next++
	id := l.next
	l.list = append(l.list, listener[F]{id: id, fn: fn, once: once})
	l.mu.Unlock()
	return func() { l.remove(id) }
}

func (l *listeners[F]) remove(id uint64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i, e := range l.list {
		if e.id == id {
			l.list = append(l.list[:i:i], l.list[i+1:]...)
			return
		}
	}
}

// snapshot returns the current listeners, dropping once-listeners from the
// list, so they can be called without holding the lock.
func (l *listeners[F]) snapshot() []F {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.list) == 0 {
		return nil
	}
	fns := make([]F, len(l.list))
	kept := l.list[:0:0]
	for i, e := range l.list {
		fns[i] = e.fn
		if !e.once {
			kept = append(kept, e)
		}
	}
	l.list = kept
	return fns
}

func (l *listeners[F]) len() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.list)
}

func (l *listeners[F]) clear() {
	l.mu.Lock()
	l.list = nil
	l.mu.Unlock()
}

// fire calls listeners of an event without arguments.
func fire(l *listeners[func()]) {
	for _, fn := range l.snapshot() {
		fn()
	}
}

// fire1 calls listeners of an event with one argument.
func fire1[A any](l *listeners[func(A)], a A) {
	for _, fn := range l.snapshot() {
		fn(a)
	}
}
