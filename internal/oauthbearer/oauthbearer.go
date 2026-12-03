// Package oauthbearer signs in to a mail server with an OAuth 2.0 access
// token, with the SASL mechanism OAUTHBEARER (RFC 7628).
package oauthbearer

import (
	"github.com/emersion/go-sasl"
)

// NewClient returns a SASL client that signs username in with token.
//
// It is go-sasl's own, except in how it takes a refusal. A server refuses a
// token with a challenge first, and with its reply to the command only once
// the client has answered that. go-sasl's client ends the exchange at the
// challenge, with an error that tells nothing of the reply: a token refused
// and an authentication backend that is down looked the same.
func NewClient(username, token string) sasl.Client {
	return client{sasl.NewOAuthBearerClient(&sasl.OAuthBearerOptions{Username: username, Token: token})}
}

type client struct{ sasl.Client }

// Next answers the server's error with the dummy response RFC 7628 section
// 3.2.3 asks for. The server then ends the command with its own reply.
func (client) Next([]byte) ([]byte, error) {
	return []byte{0x01}, nil
}
