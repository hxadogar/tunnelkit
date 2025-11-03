package server

import (
	"net"
	"testing"
)

func TestRegistrySessionLifecycle(t *testing.T) {
	registry := NewRegistry()
	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()

	id := registry.NewSession(serverConn)
	taken, err := registry.TakeSession(id)
	if err != nil {
		t.Fatalf("TakeSession returned error: %v", err)
	}
	if taken == nil {
		t.Fatalf("expected a connection")
	}
	if _, err := registry.TakeSession(id); err == nil {
		t.Fatalf("expected missing session error")
	}
}
