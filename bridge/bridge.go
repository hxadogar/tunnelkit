package bridge

import (
	"io"
	"net"
	"sync"
)

func Join(left, right net.Conn) {
	var wg sync.WaitGroup
	wg.Add(2)

	copySide := func(dst, src net.Conn) {
		defer wg.Done()
		_, _ = io.Copy(dst, src)
		if tcp, ok := dst.(*net.TCPConn); ok {
			_ = tcp.CloseWrite()
			return
		}
		_ = dst.Close()
	}

	go copySide(left, right)
	go copySide(right, left)
	wg.Wait()
	_ = left.Close()
	_ = right.Close()
}
