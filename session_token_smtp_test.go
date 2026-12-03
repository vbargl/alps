package alps

import (
	"bufio"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/migadu/alps/provider"
	"github.com/migadu/go-smtp"
)

// A session with an access token submits mail with the one its last request
// brought, and a refusal of it is one of the sign-in, not of the connection.
func TestDoSMTP_SignsInWithTheAccessToken(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				r := bufio.NewReader(c)
				io.WriteString(c, "220 localhost ESMTP\r\n")
				for {
					line, err := r.ReadString('\n')
					if err != nil {
						return
					}
					f := strings.Fields(line)
					switch {
					case len(f) == 3 && f[0] == "AUTH" && f[1] == "OAUTHBEARER":
						ir, _ := base64.StdEncoding.DecodeString(f[2])
						if strings.Contains(string(ir), "a=ada@example.test,\x01auth=Bearer renewed\x01") {
							io.WriteString(c, "235 2.7.0 in\r\n")
							continue
						}
						io.WriteString(c, "334 e30=\r\n")
						r.ReadString('\n')
						io.WriteString(c, "535 5.7.8 no\r\n")
					case len(f) > 0 && f[0] == "EHLO":
						io.WriteString(c, "250-localhost\r\n250 AUTH PLAIN OAUTHBEARER\r\n")
					case len(f) > 0 && f[0] == "QUIT":
						io.WriteString(c, "221 bye\r\n")
						return
					default:
						io.WriteString(c, "250 OK\r\n")
					}
				}
			}()
		}
	}()
	dial := func(string) (*smtp.Client, error) { return smtp.Dial(ln.Addr().String()) }
	sm := newSessionManager(nil, dial, &NilLogger{}, 0, false, nil, 30*time.Minute, time.Hour, 0, 0, 0, 0, 0)
	s := &Session{manager: sm, closed: make(chan struct{}), username: "ada@example.test"}

	expired, renewed := "expired", "renewed"
	s.accessToken.Store(&expired)
	var refused provider.AuthError
	if err := s.DoSMTP(func(*smtp.Client) error { return nil }); !errors.As(err, &refused) {
		t.Errorf("an expired token: got %v, want an AuthError", err)
	}
	s.accessToken.Store(&renewed)
	if err := s.DoSMTP(func(*smtp.Client) error { return nil }); err != nil {
		t.Errorf("a renewed token: %v", err)
	}
}
