package server

import (
	"bufio"
	"fmt"
	"log"
	"net"

	"github.com/hxadogar/tunnelkit/bridge"
	"github.com/hxadogar/tunnelkit/config"
	"github.com/hxadogar/tunnelkit/protocol"
)

func Run(cfg config.ServerConfig) error {
	registry := NewRegistry()

	controlListener, err := net.Listen("tcp", cfg.ControlAddr)
	if err != nil {
		return err
	}
	defer controlListener.Close()

	dataListener, err := net.Listen("tcp", cfg.DataAddr)
	if err != nil {
		return err
	}
	defer dataListener.Close()

	publicListener, err := net.Listen("tcp", cfg.PublicAddr)
	if err != nil {
		return err
	}
	defer publicListener.Close()

	go acceptControl(controlListener, registry, cfg.Token)
	go acceptData(dataListener, registry, cfg.Token)

	for {
		conn, err := publicListener.Accept()
		if err != nil {
			return err
		}
		go handlePublicConn(conn, registry)
	}
}

func acceptControl(listener net.Listener, registry *Registry, token string) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		go handleControlConn(conn, registry, token)
	}
}

func handleControlConn(conn net.Conn, registry *Registry, token string) {
	reader := bufio.NewReader(conn)
	message, err := protocol.Read(reader)
	if err != nil {
		_ = conn.Close()
		return
	}
	if message.Command != "REGISTER" || len(message.Args) < 2 {
		_ = protocol.Write(conn, "ERR", "expected REGISTER <name> <token>")
		_ = conn.Close()
		return
	}
	if token != "" && message.Args[1] != token {
		_ = protocol.Write(conn, "ERR", "invalid-token")
		_ = conn.Close()
		return
	}

	registry.SetAgent(message.Args[0], conn)
	_ = protocol.Write(conn, "OK", "registered")

	for {
		message, err = protocol.Read(reader)
		if err != nil {
			_ = conn.Close()
			return
		}
		if message.Command == "PING" {
			_ = protocol.Write(conn, "PONG")
		}
	}
}

func acceptData(listener net.Listener, registry *Registry, token string) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		go handleDataConn(conn, registry, token)
	}
}

func handleDataConn(conn net.Conn, registry *Registry, token string) {
	reader := bufio.NewReader(conn)
	message, err := protocol.Read(reader)
	if err != nil {
		_ = conn.Close()
		return
	}
	if message.Command != "CONNECT" || len(message.Args) < 2 {
		_ = protocol.Write(conn, "ERR", "expected CONNECT <session> <token>")
		_ = conn.Close()
		return
	}
	if token != "" && message.Args[1] != token {
		_ = protocol.Write(conn, "ERR", "invalid-token")
		_ = conn.Close()
		return
	}

	publicConn, err := registry.TakeSession(message.Args[0])
	if err != nil {
		_ = protocol.Write(conn, "ERR", err.Error())
		_ = conn.Close()
		return
	}

	_ = protocol.Write(conn, "OK", "connected")
	bridge.Join(publicConn, conn)
}

func handlePublicConn(conn net.Conn, registry *Registry) {
	agent, ok := registry.Agent()
	if !ok {
		_ = conn.Close()
		return
	}

	sessionID := registry.NewSession(conn)
	agent.mu.Lock()
	err := protocol.Write(agent.Conn, "OPEN", sessionID)
	agent.mu.Unlock()
	if err != nil {
		log.Printf("failed to notify agent %s: %v", agent.Name, err)
		_ = conn.Close()
		return
	}

	fmt.Printf("opened session %s for %s\n", sessionID, agent.Name)
}
