# 04: Forgot password guidance and Selective SSR ADR

**What to build:** **Staff Members** who cannot remember their password see a **"Forgot password?"** link aligned right with the Password label above the password input on `/login` that navigates to `/forgot-password` with administrator-contact recovery instructions and a link back to `/login`, and the Selective SSR architecture decision is recorded as ADR-0004.

**Blocked by:** 01: Staff Member provisioning and core credential login

**Status:** ready-for-agent

- [ ] `/login` renders a **"Forgot password?"** link aligned to the right of the `Password` label directly above the password input, navigating to `/forgot-password`.
- [ ] `/forgot-password` (`ssr: false`) renders a clean, centered guidance page instructing the **Staff Member** to contact a museum administrator to reset their credentials, with a clear link back to `/login`.
- [ ] ADR-0004 documents the Selective SSR decision (single TanStack Start frontend with full SSR for public museum routes and `ssr: false` client-only SPA for `/admin/*`, `/login`, and `/forgot-password`).
- [ ] Automated frontend tests verify navigating from `/login` via **"Forgot password?"** to `/forgot-password` and back to `/login`.
