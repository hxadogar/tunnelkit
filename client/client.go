package client

import (
	"bufio"
	"fmt"
	"net"
	"time"

	"github.com/hxadogar/tunnelkit/bridge"
	"github.com/hxadogar/tunnelkit/config"
	"github.com/hxadogar/tunnelkit/protocol"
)

func Run(cfg config.ClientConfig) error {
	controlConn, err := net.Dial("tcp", cfg.ControlAddr)
	if err != nil {
		return err
	}
	defer controlConn.Close()

	if err := protocol.Write(controlConn, "REGISTER", cfg.Name, cfg.Token); err != nil {
		return err
	}

	reader := bufio.NewReader(controlConn)
	reply, err := protocol.Read(reader)
	if err != nil {
		return err
	}
	if reply.Command != "OK" {
		return fmt.Errorf("register failed")
	}
	startHeartbeat(controlConn)

	for {
		message, err := protocol.Read(reader)
		if err != nil {
			return err
		}

		switch message.Command {
		case "OPEN":
			if len(message.Args) < 1 {
				continue
			}
			go connectSession(cfg, message.Args[0])
		case "PONG":
		}
	}
}

func startHeartbeat(conn net.Conn) {
	ticker := time.NewTicker(20 * time.Second)
	go func() {
		defer ticker.Stop()
		for range ticker.C {
			_ = protocol.Write(conn, "PING")
		}
	}()
}

func connectSession(cfg config.ClientConfig, sessionID string) error {
	upstream, err := net.Dial("tcp", cfg.DataAddr)
	if err != nil {
		return err
	}

	if err := protocol.Write(upstream, "CONNECT", sessionID, cfg.Token); err != nil {
		_ = upstream.Close()
		return err
	}
	reply, err := protocol.Read(bufio.NewReader(upstream))
	if err != nil {
		_ = upstream.Close()
		return err
	}
	if reply.Command != "OK" {
		_ = upstream.Close()
		return fmt.Errorf("connect failed")
	}

	target, err := net.Dial("tcp", cfg.TargetAddr)
	if err != nil {
		_ = upstream.Close()
		return err
	}

	bridge.Join(upstream, target)
	return nil
}
