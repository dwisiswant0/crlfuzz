package crlfuzz

import (
	"io"
	"net"
	"net/http"
	"sync/atomic"
	"testing"
)

// Regression test for #44: fuzz payloads contain raw CR/LF/TAB control
// characters and invalid percent-escapes in the URL. The standard net/http
// client rejects them with "net/url: invalid control character in URL" /
// "invalid URL escape" so the request is never sent. The raw-socket sender
// must deliver every generated URL with no client-side error.
func TestScanSendsEveryFuzzURL(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	var conns int64
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			atomic.AddInt64(&conns, 1)
			go func(c net.Conn) {
				defer c.Close()
				_, _ = io.WriteString(c, "HTTP/1.1 200 OK\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
			}(c)
		}
	}()

	target := "http://" + ln.Addr().String() + "/"
	urls := GenerateURL(target)

	if len(urls) != 164 {
		t.Fatalf("GenerateURL returned %d URLs, want 164", len(urls))
	}

	for _, u := range urls {
		if _, err := Scan(u, http.MethodGet, "", nil, ""); err != nil {
			t.Fatalf("Scan(%q) returned error: %v", u, err)
		}
	}

	if n := atomic.LoadInt64(&conns); n != int64(len(urls)) {
		t.Fatalf("server received %d connections, want %d", n, len(urls))
	}
}
