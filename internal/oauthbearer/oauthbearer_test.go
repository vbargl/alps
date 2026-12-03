package oauthbearer

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClientSendsTheTokenAndOutlivesARefusal(t *testing.T) {
	c := NewClient("ada@example.test", "token")
	mech, ir, err := c.Start()
	require.NoError(t, err)
	assert.Equal(t, "OAUTHBEARER", mech)
	assert.Equal(t, "n,a=ada@example.test,\x01auth=Bearer token\x01\x01", string(ir))

	// The server's reply to the command comes only after this.
	resp, err := c.Next([]byte(`{"status":"invalid_token"}`))
	require.NoError(t, err)
	assert.Equal(t, []byte{0x01}, resp)
}
