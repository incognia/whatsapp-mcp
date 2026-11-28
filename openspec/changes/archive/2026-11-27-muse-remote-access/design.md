# Design

## Context

See `proposal.md` (Why). The parts of the current system that shape the approach:

- **Bridge (`whatsapp-bridge/`).**
  - `startRESTServer` in `main.go` serves on `restBindAddr()` (`BIND_ADDR`, default `127.0.0.1`) with `http.DefaultServeMux`.
  - Only the listener routes are wrapped, by `requireLocalAdmin` in `listeners_api.go`, which does the `Origin`, `Content-Type` and `Host` checks plus the optional `WEBHOOK_ADMIN_TOKEN`.
  - `/api/send` goes through `newSendHandler` and `sendGuard` (`send_guardrails.go`): read-only mode, the allowlist, the rate limit and the protected-file checks.
  - `/api/download` and `/api/history/backfill` have no checks at all.
- **MCP server (`whatsapp-mcp-server/`).**
  - Runs `mcp.run(transport='stdio')` on `mcp` 1.6.0, which predates Streamable HTTP.
  - Reads `store/messages.db` directly for every read tool.
  - Calls the bridge only for send, download, backfill and listeners, through a hard-coded `WHATSAPP_API_BASE_URL = "http://localhost:8080/api"`.
  - Sends `WEBHOOK_ADMIN_TOKEN` only on listener calls.
  - `writing_tool()` already hides the changing tools in read-only mode.
- **Muse.** It joins the user's tailnet as a client-only device and reaches private TCP services through its built-in proxy. It cannot read the Mac's SQLite file or run the bridge.

## Goals / Non-Goals

**Goals:**
- Muse can read chats and send approved text to one allowlisted recipient (the shop bot) over the tailnet, with every limit enforced on the Mac.
- A stolen remote token is worth as little as possible: it can send nothing by default, never sends files, never manages listeners and is rate-limited.
- Local stdio use with no new variables is unchanged.

**Non-Goals:**
- Exposing the bridge itself beyond loopback for this use case. It stays on `127.0.0.1`, and only the MCP HTTP server listens on the Tailscale address.
- Fixing how interactive or button messages from shop bots are stored (upstream #45, `TODO.md` section 1). See Risks.
- Multi-user or per-client tokens, OAuth, or TLS inside the tailnet. WireGuard already encrypts tailnet traffic.

## Decisions

### 1. Remote read access through Streamable HTTP on the MCP server, not REST read endpoints

The MCP server runs on the Mac and listens on its Tailscale IP. Muse connects to it as a remote MCP client.

- **Rejected, option (a): new `GET /api/chats…` endpoints in the bridge.**
  - The formatting, sender naming and untrusted-content markers live in Python today (`wrap_message_text`, `UNTRUSTED_NOTICE`, the server instructions). Porting them to Go would duplicate security-relevant logic, and the two copies would drift.
  - Muse would get a bespoke HTTP API instead of MCP tools.
  - `WHATSAPP_API_BASE_URL` alone does not help with (a): an MCP server running in Muse's VM would still read a `messages.db` that only exists on the Mac.
- **Chosen, option (b).** The remote client gets exactly the tools, markers and instructions local Claude gets. The new code is a transport plus two small checks.

### 2. Two tokens with different privileges, instead of one

The `TODO.md` asked for one token if possible. One token cannot express "local Claude may send anywhere, Muse only to the shop bot", and that is the point of the use case. So:

- **`WHATSAPP_API_TOKEN`:** full access. Optional on loopback, mandatory for a non-loopback bind. `WEBHOOK_ADMIN_TOKEN` is kept as an alias for existing setups.
- **`WHATSAPP_REMOTE_TOKEN`:** restricted. Muse presents it to the MCP HTTP server, and the remote MCP process presents the same value to the bridge, so the bridge knows the call is remote and applies the remote profile.

Using the same value at both hops keeps one secret to manage for the remote path.

- **Rejected: a per-process `WHATSAPP_SEND_ALLOWED`.** The allowlist is a bridge setting shared by every caller, so restricting it for Muse would also restrict local Claude.
- **Rejected: checks in the MCP server only.** `AGENTS.md` forbids moving a guardrail to the MCP server only.

### 3. Remote profile enforced in the bridge, closed by default

`sendGuard` gains a remote flavour. The remote allowlist must contain the recipient: empty means refuse everything. The remote rate defaults to `10/60`. `media_path` is refused, and the listener routes answer `403`. Each check runs after the existing global checks, so `WHATSAPP_READ_ONLY` and `WHATSAPP_SEND_ALLOWED` still win.

### 4. One auth wrapper for every bridge route

A new `api_auth.go` holds the token configuration, the start-up validation and one `requireAuth(next, kind)` wrapper. It resolves each request to `full`, `remote` or `none`; `none` is allowed only on loopback with no full-access token. `startRESTServer` wraps every route with it, including future ones, by registering through a helper. `requireLocalAdmin` keeps only its `Origin`, `Content-Type` and `Host` checks and reads the caller's profile from the request context to refuse the remote one.

Testing follows the repo's dependency-injection pattern: the wrapper takes the config, so tests use `httptest` with no live client.

### 5. MCP HTTP server: Starlette middleware around FastMCP's Streamable HTTP app

The plan is to upgrade `mcp` to a 1.x release that provides `FastMCP.streamable_http_app()`, which exists from 1.8 on. The exact version is pinned in `uv.lock` during implementation, after running the existing tool tests.

- In HTTP mode, `main.py` builds that app, wraps it in a small ASGI middleware that does bearer, `Origin` and `Host` checks before any MCP handling, and runs it with uvicorn on `WHATSAPP_MCP_BIND:WHATSAPP_MCP_PORT`.
- The tool set is decided at registration time, extending `writing_tool()` with a `remote_safe` flag. Unregistered tools cannot be called, which is stronger than a runtime refusal.

**Rejected: `mcp.run(transport="streamable-http")`.** It offers no hook for auth or for refusing a wildcard host before it binds.

### 6. Configuration and launchd outside the repository

- Settings live in `~/Library/Application Support/whatsapp-mcp/env`, mode `0600`. launchd does not read env files, so each plist runs a tiny wrapper script, `deploy/run-with-env.sh`, that sources that file and `exec`s the program.
- The repo ships `deploy/launchd/*.plist.example` and `deploy/env.example` with fictitious values only. The installed copies live in `~/Library/LaunchAgents/`.
- Logs go to `~/Library/Logs/whatsapp-bridge.log` and `~/Library/Logs/whatsapp-mcp-remote.log`.

### 7. Tailscale address

The user reads it with `tailscale ip -4` and puts it in `WHATSAPP_MCP_BIND`. Detecting it automatically was rejected: an explicit value cannot silently become a wildcard when Tailscale is down. If the address is missing, the bind fails and launchd retries it.

### 8. Host names accepted besides the bind address

The remote client may reach the Mac by its Tailscale MagicDNS name instead of its IP, and the Host check refused that. `WHATSAPP_MCP_ALLOWED_HOSTS` lists exact host names to accept as well; wildcards are refused, so a DNS-rebinding page still cannot pick a name that passes. The same list feeds the SDK's own allowed-hosts check. Rejected: accepting any `*.ts.net` name, which would accept other tailnets' names too.

## Risks / Trade-offs

- **[Remote token leaked]** → It can send only to the allowlisted recipients, at 10 per minute and 60 per hour, with no files and no listener changes. To revoke it, rotate the value in the env file and restart both units. It is reachable only from the tailnet.
- **[Muse reaches the bridge directly]** → It cannot, because the bridge stays on loopback. If someone later binds the bridge beyond loopback, `bridge-api-auth` forces a token there.
- **[A prompt-injected Muse sends unapproved text to the shop bot]** → The bridge cannot know whether the user approved a text. The approval step lives in Muse's workflow. The allowlist limits any damage to that one recipient, and the rate limit caps the volume. This residual risk is documented in the README.
- **[Shop bots use interactive or button messages]** → Upstream #45 means their text may be missing from `list_messages`. This is noted in the docs as a known limitation and tracked in `TODO.md` section 1.
- **[`mcp` upgrade changes FastMCP behaviour]** → The upgrade is its own task, with the full pytest suite run before any HTTP code is written.
- **[The binary lives in iCloud Drive]** → `~/Code` is in iCloud, and an evicted ("dataless") binary or `.venv` makes launchd start slowly or fail. The docs tell the user to mark the repo folder "Keep Downloaded" or to install the bridge binary outside iCloud.
- **[Tailscale is down at boot]** → The MCP HTTP unit fails to bind and launchd retries it (`KeepAlive`). The bridge is unaffected.

## Migration Plan

1. Deploy the bridge and the MCP server with no new variables. Behaviour is unchanged.
2. Anyone already using a non-loopback `BIND_ADDR` must set `WHATSAPP_API_TOKEN` (or keep their `WEBHOOK_ADMIN_TOKEN`) before upgrading, or the bridge will refuse to start. The CHANGELOG entry carries this as **BREAKING**.
3. For Muse:
   1. Install Tailscale and join the VM.
   2. Create the env file with `WHATSAPP_REMOTE_TOKEN`, an empty `WHATSAPP_REMOTE_SEND_ALLOWED` and `WHATSAPP_MCP_BIND`.
   3. Load both units.
   4. Check read-only access from Muse.
   5. Only then add the shop bot's number to `WHATSAPP_REMOTE_SEND_ALLOWED`.
4. Rollback: unload the MCP HTTP unit. The bridge keeps working for local use.
