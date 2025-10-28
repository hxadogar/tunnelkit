package protocol

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

type Message struct {
	Command string
	Args    []string
}

func Read(reader *bufio.Reader) (Message, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		return Message{}, err
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return Message{}, io.EOF
	}

	parts := strings.Fields(line)
	if len(parts) == 0 {
		return Message{}, io.EOF
	}

	return Message{
		Command: parts[0],
		Args:    parts[1:],
	}, nil
}

func Write(writer io.Writer, command string, args ...string) error {
	line := command
	if len(args) > 0 {
		line += " " + strings.Join(args, " ")
	}
	_, err := fmt.Fprintf(writer, "%s\n", line)
	return err
}
