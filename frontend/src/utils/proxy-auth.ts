import type { LoginNotice } from './login-notice';

const RELOAD_INTERVAL = 10_000;

/**
 * Where to go to sign out, when a reverse proxy signs users in
 * ([server.proxy_auth]), and null when alps does. The server writes it into the
 * page it serves (see brandedShell in branding.go).
 */
export function proxyLogoutURL(): string | null {
  return document.querySelector<HTMLMetaElement>('meta[name="alps-proxy-logout"]')?.content || null;
}

/** Whether `notice` is of a session that was ended on purpose. */
function endedOnPurpose(notice: LoginNotice | null): boolean {
  return notice === 'signedOut' || notice === 'signedOutDraftsKept'
    || notice === 'inactivitySignedOut' || notice === 'inactivitySignedOutDraftsKept';
}

/**
 * Where the sign-in page sends a user the proxy signs in: to end the proxy's
 * session after a sign-out, and otherwise to the page again, whose load is what
 * signs them in. Null is to stay, when the page has only just loaded and led
 * here all the same: it would go on loading without end.
 */
export function proxySignInTarget(notice: LoginNotice | null, logoutURL: string, sinceLoad = performance.now()): string | null {
  if (endedOnPurpose(notice)) return logoutURL;
  return sinceLoad < RELOAD_INTERVAL ? null : '/';
}
