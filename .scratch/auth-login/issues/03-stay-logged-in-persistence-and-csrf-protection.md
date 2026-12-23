# 03: Stay logged in session persistence and CSRF protection

**What to build:** **Staff Members** can toggle a **"Stay logged in"** switch on `/login` (defaulting to Off) to choose between a browser-session cookie (cleared on browser close, 24-hour server cap) and a persistent 30-day session cookie, while all state-changing cookie-authenticated HTTP requests are protected against cross-origin request forgery.

**Blocked by:** 01: Staff Member provisioning and core credential login

**Status:** ready-for-agent

- [ ] On `POST /api/v1/auth/login`, `stayLoggedIn: false` issues a non-persistent browser-session cookie (no `Max-Age`/`Expires`, cleared on browser close) with a 24-hour server-side lifetime cap.
- [ ] On `POST /api/v1/auth/login`, `stayLoggedIn: true` issues a persistent cookie with a 30-day lifetime (configurable via environment variable), while keeping `HttpOnly`, `SameSite=Lax`, and configurable `Secure`.
- [ ] Cross-origin CSRF protection middleware is wired into the HTTP router to validate `Sec-Fetch-Site` / `Origin` on state-changing HTTP methods (`POST`, `PUT`, `PATCH`, `DELETE`), rejecting cross-origin requests with RFC 9457 `ProblemDetails` while allowing same-origin requests.
- [ ] `/login` renders a **"Stay logged in"** `shadcn` `Switch` (added via the `shadcn` CLI, defaulting to Off) between the password input and the **"Sign in"** button, sending its boolean state as `stayLoggedIn` in the login payload.
- [ ] Automated tests verify cookie persistence/expiry attributes for both `stayLoggedIn` states, CSRF rejection of cross-origin state-changing requests (and acceptance of same-origin requests), and the UI switch default and submission behavior across both HTTP router and Vitest/Testing Library seams.
