package client

import (
	"bufio"
	"net"
	"testing"
	"time"

	"github.com/hxadogar/tunnelkit/protocol"
)

func TestHeartbeatSendsPing(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()

	startHeartbeat(client)
	_ = server.SetReadDeadline(time.Now().Add(25 * time.Second))

	message, err := protocol.Read(bufio.NewReader(server))
	if err != nil {
		t.Fatalf("Read returned error: %v", err)
	}
	if message.Command != "PING" {
		t.Fatalf("expected PING, got %s", message.Command)
	}
}
