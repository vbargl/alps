package imap

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/migadu/alps/provider"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// listenOAuth is an IMAP server that takes the token "good" with OAUTHBEARER,
// and ends the exchange with refusal for any other.
func listenOAuth(t *testing.T, caps, refusal string) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				r := bufio.NewReader(c)
				fmt.Fprintf(c, "* OK [CAPABILITY %s] ready\r\n", caps)
				for {
					line, err := r.ReadString('\n')
					if err != nil {
						return
					}
					f := strings.Fields(line)
					if len(f) < 2 {
						return
					}
					switch strings.ToUpper(f[1]) {
					case "AUTHENTICATE":
						var ir string
						if len(f) > 3 {
							ir = f[3]
						} else {
							fmt.Fprint(c, "+ \r\n")
							ir, _ = r.ReadString('\n')
						}
						data, _ := base64.StdEncoding.DecodeString(strings.TrimSpace(ir))
						if string(data) == "n,a=ada@example.test,\x01auth=Bearer good\x01\x01" {
							fmt.Fprintf(c, "%s OK [CAPABILITY %s] in\r\n", f[0], caps)
							continue
						}
						fmt.Fprintf(c, "+ %s\r\n", base64.StdEncoding.EncodeToString([]byte(`{"status":"invalid_token"}`)))
						if dummy, _ := r.ReadString('\n'); strings.TrimSpace(dummy) != "AQ==" {
							return
						}
						fmt.Fprintf(c, "%s %s\r\n", f[0], refusal)
					case "LOGIN":
						fmt.Fprintf(c, "%s BAD no passwords here\r\n", f[0])
					case "CAPABILITY":
						fmt.Fprintf(c, "* CAPABILITY %s\r\n%s OK done\r\n", caps, f[0])
					case "LOGOUT":
						fmt.Fprintf(c, "* BYE\r\n%s OK\r\n", f[0])
						return
					default:
						fmt.Fprintf(c, "%s OK\r\n", f[0])
					}
				}
			}()
		}
	}()
	return ln.Addr().String()
}

func tokenFactory(t *testing.T, addr string) provider.AuthenticatedProviderFactory {
	t.Helper()
	opts, err := (&Config{Server: "imap+insecure://" + addr}).ToOptions()
	require.NoError(t, err)
	return opts.(provider.TokenAuthenticator).CreateTokenFactory(5*time.Second, false)
}

func TestTokenSignIn(t *testing.T) {
	for _, caps := range []string{"IMAP4rev1 AUTH=OAUTHBEARER SASL-IR", "IMAP4rev1 AUTH=OAUTHBEARER", "IMAP4rev1 LOGINDISABLED AUTH=OAUTHBEARER"} {
		connect := tokenFactory(t, listenOAuth(t, caps, "NO [AUTHENTICATIONFAILED] no"))
		p, err := connect("ada@example.test", "good")
		require.NoError(t, err, caps)
		p.Close()

		_, err = connect("ada@example.test", "expired")
		var refused provider.AuthError
		assert.ErrorAs(t, err, &refused, caps)
	}
}

// A backend that is down says nothing of the token.
func TestTokenSignInTellsAnOutageFromARefusal(t *testing.T) {
	connect := tokenFactory(t, listenOAuth(t, "IMAP4rev1 AUTH=OAUTHBEARER SASL-IR", "NO [UNAVAILABLE] later"))
	_, err := connect("ada@example.test", "any")
	require.Error(t, err)
	var refused provider.AuthError
	assert.NotErrorAs(t, err, &refused)
}

func TestTokenSignInNeedsTheMechanism(t *testing.T) {
	connect := tokenFactory(t, listenOAuth(t, "IMAP4rev1 AUTH=PLAIN", "NO no"))
	_, err := connect("ada@example.test", "good")
	assert.ErrorContains(t, err, "OAUTHBEARER")
}
