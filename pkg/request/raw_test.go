package request

import (
	"bufio"
	"net"
	"strings"
	"testing"
)

// TestRawRequestSendsCRLFVerbatim is a regression test for issue #44:
// payloads whose URL contains raw CRLF characters were rejected by
// net/http ("net/url: invalid control character in URL"), so no fuzz
// request was ever sent. RawRequest must write the request target
// byte-for-byte and return the parsed response headers.
func TestRawRequestSendsCRLFVerbatim(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	received := make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		br := bufio.NewReader(conn)
		var sb strings.Builder
		for {
			line, err := br.ReadString('\n')
			sb.WriteString(line)
			if err != nil || line == "\r\n" {
				break
			}
		}
		received <- sb.String()

		resp := "HTTP/1.1 200 OK\r\nContent-Length: 0\r\n"
		if strings.Contains(sb.String(), "X-Injected-Header-By:") {
			resp += "X-Injected-Header-By: CRLFuzz\r\n"
		}
		resp += "\r\n"
		_, _ = conn.Write([]byte(resp))
	}()

	target := "http://" + ln.Addr().String() + "/\r\nX-Injected-Header-By: CRLFuzz"
	resp, err := RawRequest("GET", target, "", nil, "")
	if err != nil {
		t.Fatalf("RawRequest: %v", err)
	}

	raw := <-received
	if !strings.Contains(raw, "GET /\r\nX-Injected-Header-By: CRLFuzz HTTP/1.1") {
		t.Errorf("request target not sent verbatim, got:\n%q", raw)
	}
	if got := resp.Header.Get("X-Injected-Header-By"); got != "CRLFuzz" {
		t.Errorf("injected header missing from response, got %q", got)
	}
}

// TestSplitTargetWithControlCharacters ensures splitTarget does not
// reject a URL containing raw control characters.
func TestSplitTargetWithControlCharacters(t *testing.T) {
	scheme, host, target, err := splitTarget("http://example.com:8080/a\r\nb?c=d")
	if err != nil {
		t.Fatalf("splitTarget: %v", err)
	}
	if scheme != "http" || host != "example.com:8080" || target != "/a\r\nb?c=d" {
		t.Errorf("unexpected split: %q %q %q", scheme, host, target)
	}
}
