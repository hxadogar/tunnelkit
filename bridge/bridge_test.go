package bridge

import (
	"io"
	"net"
	"testing"
)

func TestJoinCopiesTraffic(t *testing.T) {
	leftServer, leftClient := net.Pipe()
	rightServer, rightClient := net.Pipe()

	done := make(chan struct{})
	go func() {
		Join(leftServer, rightServer)
		close(done)
	}()

	go func() {
		_, _ = leftClient.Write([]byte("ping"))
		_ = leftClient.Close()
	}()

	data, err := io.ReadAll(rightClient)
	if err != nil {
		t.Fatalf("ReadAll returned error: %v", err)
	}
	if string(data) != "ping" {
		t.Fatalf("unexpected data: %q", data)
	}
	_ = rightClient.Close()
	<-done
}
