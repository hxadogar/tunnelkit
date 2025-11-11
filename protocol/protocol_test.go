package protocol

import (
	"bufio"
	"bytes"
	"testing"
)

func TestWriteAndRead(t *testing.T) {
	var buffer bytes.Buffer
	if err := Write(&buffer, "OPEN", "12"); err != nil {
		t.Fatalf("Write returned error: %v", err)
	}

	message, err := Read(bufio.NewReader(&buffer))
	if err != nil {
		t.Fatalf("Read returned error: %v", err)
	}
	if message.Command != "OPEN" || len(message.Args) != 1 || message.Args[0] != "12" {
		t.Fatalf("unexpected message: %+v", message)
	}
}
