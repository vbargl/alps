import { afterEach, describe, expect, it, vi } from 'vitest';
import { proxyLogoutURL, proxySignInTarget } from '../src/utils/proxy-auth';
import { MessageCache } from '../src/utils/message-cache';
import { LoginPage } from '../src/pages/login-page';

const LOGOUT = '/oauth2/sign_out';

function servedByProxy() {
  const meta = document.createElement('meta');
  meta.name = 'alps-proxy-logout';
  meta.content = LOGOUT;
  document.head.append(meta);
}

afterEach(() => {
  vi.restoreAllMocks();
  document.querySelector('meta[name="alps-proxy-logout"]')?.remove();
  document.body.replaceChildren();
  sessionStorage.clear();
});

describe('sign-in by a reverse proxy', () => {
  it('is off unless the page says otherwise', () => {
    expect(proxyLogoutURL()).toBeNull();
    servedByProxy();
    expect(proxyLogoutURL()).toBe(LOGOUT);
  });

  it.each(['signedOut', 'signedOutDraftsKept', 'inactivitySignedOut', 'inactivitySignedOutDraftsKept'] as const)(
    'ends the proxy session after %s', (notice) => {
      expect(proxySignInTarget(notice, LOGOUT)).toBe(LOGOUT);
      expect(proxySignInTarget(notice, LOGOUT)).toBe(LOGOUT);
    });

  it('loads the page again for an expired session, but not without end', () => {
    expect(proxySignInTarget('sessionExpired', LOGOUT, 60_000)).toBe('/');
    expect(proxySignInTarget(null, LOGOUT, 60_000)).toBe('/');
    expect(proxySignInTarget('sessionExpired', LOGOUT, 1_000)).toBeNull();
  });

  it('offers a way in, and no password form, when the page stays', async () => {
    servedByProxy();
    vi.spyOn(performance, 'now').mockReturnValue(1_000);
    const page = new LoginPage();
    document.body.append(page);
    await page.updateComplete;
    expect(page.shadowRoot!.querySelector('form')).toBeNull();
    expect(page.shadowRoot!.querySelector('a.submit-btn')?.getAttribute('href')).toBe('/');
  });

  it('forgets the messages of the user before', () => {
    sessionStorage.setItem('alps_msg_INBOX_1_html', '{}');
    const before = MessageCache.generation();
    window.dispatchEvent(new CustomEvent('alps-active-user-changed'));
    expect(sessionStorage.getItem('alps_msg_INBOX_1_html')).toBeNull();
    expect(MessageCache.generation()).not.toBe(before);
  });
});
