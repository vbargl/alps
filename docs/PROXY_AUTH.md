# Sign-in by a Reverse Proxy

With `[server.proxy_auth]`, a reverse proxy such as [oauth2-proxy](https://oauth2-proxy.github.io/oauth2-proxy/) signs users in, with an OpenID Connect provider for one, and ALPS has no sign-in page. The proxy passes on each request with the user's address and their OAuth 2.0 access token. ALPS signs in to the mail server and the submission server with that token (SASL `OAUTHBEARER`), so it never sees a password.

```toml
[server]
trusted_proxies = ["127.0.0.1/32"]

[server.proxy_auth]
enabled = true
logout_url = "/oauth2/sign_out"
```

| Option | Default | Description |
| :--- | :--- | :--- |
| `enabled` | `false` | Has the proxy sign users in. The sign-in page and password sign-ins are then off. |
| `user_header` | `X-Forwarded-Email` | The header with the user's login name at the mail server. |
| `token_header` | `X-Forwarded-Access-Token` | The header with the user's access token. |
| `logout_url` | None | Required. Where the browser goes after Sign out or an automatic sign-out: a path on the same host, or an `http(s)` address. It must end the proxy's session, and the provider's if the next visit is to ask for credentials. |

ALPS does not start with `enabled = true` and no `trusted_proxies` or no `logout_url`, or with a `[provider] type` other than `"imap"`.

## Requirements

- **The proxy is the only way in.** ALPS takes the two headers only from the addresses in `trusted_proxies`, and those addresses should be the authenticating proxy's alone. Listen on an address only the proxy can reach. A request that carries either header twice is refused.
- **The proxy replaces the headers** a browser sends under those names. oauth2-proxy does, with `--pass-user-headers` (on by default) and `--pass-access-token`.
- **The proxy renews the token** before it expires. ALPS uses the token of the session's latest request whenever it opens a connection, and does not renew it itself. With oauth2-proxy, set `--cookie-refresh` below the token's lifetime and request the scope your provider wants for a refresh token (often `offline_access`).
- **The mail server takes the token.** IMAP must list `AUTH=OAUTHBEARER`, and submission must accept `AUTH OAUTHBEARER`. With Dovecot, that is its [OAuth2 passdb](https://doc.dovecot.org/latest/core/config/auth/databases/oauth2.html), and Postfix can use Dovecot for SASL. The server decides which mailbox a token opens, so it should check that the provider has verified the address it goes by.

An example of the oauth2-proxy options that concern ALPS:

```
--upstream=http://127.0.0.1:1323
--http-address=0.0.0.0:4180
--reverse-proxy=true
--scope=openid email profile offline_access
--pass-access-token=true
--cookie-refresh=10m
--api-route=^/.+
```

`--api-route` has requests other than the page itself answered with 401 once the proxy's session has ended, where they would be redirected to the provider. The page then loads again, and the proxy signs the user in.

## What Changes

- Loading the page opens the session, and so does any later request that finds none: after a restart of ALPS, or when the session has reached `session_minutes` or `absolute_session_hours`. How long a user stays signed in is the proxy's to decide. Auto-logout in Settings still signs out an idle page, through `logout_url`.
- A session belongs to the user it was opened for. When the proxy names another one, ALPS ends it, and the page loads again with theirs.
- When the mail server refuses the token, the page says so, with 403. When the mail server is down, it answers 503, and so it does when Dovecot takes a token whose user has no mailbox, which Dovecot reports as a failure of its own.
- ALPS does not ask for a second factor, and its security keys cannot be set up: that is the provider's to do. `[webauthn]` has no effect.
- Accounts cannot be linked or switched, as a session has no password to keep.
- The sign-in page's notice of drafts kept in the browser is not shown after signing out, as the browser leaves for `logout_url`.
- The sign-in rate limits do not apply.
- Plugins that sign in with the mail password do not work: turn off `managesieve` and `password`. CalDAV and CardDAV work with separate credentials, which users enter in Settings (with a `login_key`).
- `GET /` needs the proxy's headers. A health check can ask for `/site.webmanifest`.
