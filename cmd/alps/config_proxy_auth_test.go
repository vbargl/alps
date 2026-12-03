package main

import (
	"testing"

	"github.com/migadu/alps"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProxyAuthConfig(t *testing.T) {
	cfg, err := LoadConfigString(brandingBase)
	require.NoError(t, err)
	opts, err := cfg.ToOptions()
	require.NoError(t, err)
	assert.Zero(t, opts.ProxyAuth)

	cfg, err = LoadConfigString(brandingBase + "[server.proxy_auth]\nenabled = true\nuser_header = \"X-User\"\ntoken_header = \"X-Token\"\nlogout_url = \"/out\"\n")
	require.NoError(t, err)
	opts, err = cfg.ToOptions()
	require.NoError(t, err)
	assert.Equal(t, alps.ProxyAuthOptions{Enabled: true, UserHeader: "X-User", TokenHeader: "X-Token", LogoutURL: "/out"}, opts.ProxyAuth)
}
