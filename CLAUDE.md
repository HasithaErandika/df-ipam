# DF-Atlas

Enterprise IPAM for Dialog Finance. Go backend in `api/`, React frontend in `web/`, design docs in `docs/`, Docker in `docker-compose.yml`. Run `make help` for commands. Before finishing a change, run `make lint test`.

**On branch `lite`, the product documents in `docs/product/` are the specification and override everything below.** Lite is one building, IPv4 only, one routing table, roles that administrators set up from fixed permissions (`admin` has full access), and 23 tables (18 core, 5 for Network Links). Sign-in is Microsoft Entra ID (`@dialogfinance.lk`) only; there is no development or password-free sign-in. There is no Supabase. Rules about routing domains, IPv6 counting, agents, integrations and multi-step workflows don't apply there. The rest still does: permissions not role names, audit in the same transaction, RLS on every table, no fake data, read-only towards the network.

## Read first

- `docs/README.md` for the map of the docs and the non-negotiable rules
- `docs/product/` for what the system does (start at `overview.md`)
- `docs/engineering/database.md` before changing the schema
- `docs/status.md` for what is built, what isn't and what waits on others: update it when a feature changes status
- `docs/changelog.md`: add to today's entry when you finish a change

## Hard rules

- **Secrets stay in `api/.env`** (`ENTRA_CLIENT_SECRET`, `SECRET_ENCRYPTION_KEY`, database passwords). Never put them in `web/`, logs or responses.
- **PostgreSQL runs in Docker,** with the backend and web containers, through `docker-compose.yml`. It is the only database.
- **All data goes through the Go API.** The browser never queries tables, and holds no token: the API's `HttpOnly` session cookie signs every request.
- **Microsoft Entra ID is the only way in.** Don't add a password-free or development sign-in. With `APP_ENV=production` config refuses to start without the `ENTRA_*` settings and an `https://` `APP_BASE_URL`; keep it that way.
- **Env files are `api/.env` and `web/.env` only, none at the root.** Don't commit them, and don't put secrets in code, logs or API responses.
- **Discovery never changes allocation state or ownership.** Evidence stays separate from inventory, and people approve authoritative changes. The only exception is the opt-in Intune switches (auto-approve, owner sync, leavers), audited as the system.
- **IPs are unique per routing domain,** never globally. Every subnet and IP query must respect routing context.
- **Integrations are read-only.**
- **Never enumerate an address range.** IPv6 counts need `math/big` in Go, `numeric(39,0)` in SQL and strings in JSON.

## Backend conventions

- Stack is Go, not Laravel, PHP or Python, despite parts of the brief.
- Keep HTTP in handlers, rules in services and SQL in repositories. Modules call each other's services only.
- Register every route with a permission through the route guard. A test fails on unprotected routes.
- Check permissions, never role names.
- Write the audit row in the same transaction as the change.
- Return DTOs, never database rows. Use the shared error format with a stable error code.
- All SQL is parameterised, and sort and filter fields are allowlisted.
- Never run a query per row. Keep files under 200 lines, and function cognitive complexity at 15 or less.

## Database conventions

- Schema changes go in a new numbered `.up.sql` and `.down.sql` pair in `api/migrations/`, followed by `make sql`. Never edit an applied migration.
- Every new table needs `ENABLE ROW LEVEL SECURITY`, a `dfipam_app_all` policy for `dfipam_app`, and explicit least-privilege grants. Without them it is either exposed or unreachable.
- Keep `audit_logs` and `discovery_observations` append-only.

## Auth

Sign-in is Microsoft Entra ID (`api/internal/auth/entra.go`, `api/internal/modules/signin`). It ends in a session cookie (`sessions.go`); there are no bearer tokens. In the browser only `web/src/lib/auth.ts` knows how people sign in. Authorisation stays in DF-Atlas's own tables. The first Administrator comes from `make admin EMAIL=…`.

## Frontend conventions

- Light theme only. Don't add a dark theme or theme toggle.
- Keep the blue design: colour tokens live in `web/src/index.css`.
- Show allocation and observation state as separate badges. Say "Available candidate", never "Free".
- Every data view needs loading, empty and error states.
- Dialogs are centred with a blurred background (`Modal`). No side drawers.
- Don't show fake data. Pages not built yet say so.
- Screens live in `web/src/features/<screen>`. Tabs are paths, and the query string is for filters, paging and open dialogs.
- Give each mutation a `meta.success` message, and confirm deletes and edit saves.
