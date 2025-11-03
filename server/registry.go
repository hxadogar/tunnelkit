package server

import (
	"errors"
	"net"
	"strconv"
	"sync"
	"sync/atomic"
)

type Registry struct {
	mu      sync.RWMutex
	agent   *Agent
	nextID  uint64
	pending map[string]net.Conn
}

type Agent struct {
	Name string
	Conn net.Conn
	mu   sync.Mutex
}

func NewRegistry() *Registry {
	return &Registry{
		pending: make(map[string]net.Conn),
	}
}

func (r *Registry) SetAgent(name string, conn net.Conn) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.agent = &Agent{Name: name, Conn: conn}
}

func (r *Registry) Agent() (*Agent, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.agent == nil {
		return nil, false
	}
	return r.agent, true
}

func (r *Registry) NewSession(conn net.Conn) string {
	id := atomic.AddUint64(&r.nextID, 1)
	key := strconv.FormatUint(id, 10)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.pending[key] = conn
	return key
}

func (r *Registry) TakeSession(id string) (net.Conn, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	conn, ok := r.pending[id]
	if !ok {
		return nil, errors.New("unknown session")
	}
	delete(r.pending, id)
	return conn, nil
}
