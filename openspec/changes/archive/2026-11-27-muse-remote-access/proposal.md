# Proposal

## Why

The user wants Muse, an MCP client running in a cloud VM, to work with their WhatsApp through the bridge on their Mac. The first use case is replying to a shop's WhatsApp AI bot: Muse reads the thread and drafts replies, and only text the user approves is sent, and only to that one recipient. Today this is impossible, and unsafe to attempt. The bridge's REST API has no authentication apart from the listener endpoints. `/api/send`, `/api/download` and `/api/history/backfill` trust any caller, and the MCP server reads `messages.db` directly, so a remote client cannot read chats at all. Binding the API beyond loopback today would hand the whole account to anyone who can reach the port.

## What Changes

- **Bearer token on every bridge endpoint.** A new `WHATSAPP_API_TOKEN` (full access) is checked in constant time on every REST endpoint and answers `401` without it. `WEBHOOK_ADMIN_TOKEN` keeps working as an alias.
  - Loopback without a token keeps today's behaviour, so local Claude is unaffected.
  - **BREAKING:** a non-loopback `BIND_ADDR` without a token now stops the bridge at start-up. Today it starts with the listener endpoints refused and `/api/send` open. A wildcard bind (`0.0.0.0`, `::`) logs a warning.
- **A restricted remote token for the bridge.** A second token, `WHATSAPP_REMOTE_TOKEN`, gives a narrower profile.
  - It can only send to recipients listed in `WHATSAPP_REMOTE_SEND_ALLOWED`, and sends are refused when that list is empty, so sending is off by default.
  - It is rate-limited by `WHATSAPP_REMOTE_SEND_RATE`, 10 per minute and 60 per hour by default.
  - It cannot manage listeners.
  - The existing `WHATSAPP_READ_ONLY`, allowlist, rate limit and protected-file checks still apply on top, and they stay in the bridge.
- **Streamable HTTP transport for the MCP server.** With `WHATSAPP_MCP_TRANSPORT=http`, the MCP server listens on an explicit address, the Mac's Tailscale IP.
  - It refuses to start on a wildcard address or without `WHATSAPP_REMOTE_TOKEN`.
  - It requires that token as a bearer and refuses requests that carry an `Origin` header or a foreign `Host`.
  - It calls the bridge with the remote token, so the bridge applies the remote profile.
  - Remote clients get the same read tools, with the untrusted-content markers. The only sending tool is text-only `send_message`, plus `request_chat_history`. File, audio, media-download and listener tools are not offered over HTTP.
  - This option is chosen over new REST read endpoints in the bridge; `design.md` records why.
- **Configurable bridge URL.** The MCP server reads `WHATSAPP_API_BASE_URL` (default `http://127.0.0.1:8080/api`) and `WHATSAPP_API_TOKEN` from its environment.
- **The `mcp` package moves to a release that has Streamable HTTP.** It is pinned at 1.6.0 today, which is upstream issue #83 in `TODO.md`.
- **Operations.** The repo adds example launchd units for the bridge and the remote MCP server, which read their settings from a local env file outside the repository that is never committed. It also adds Tailscale setup notes for joining and approving the Muse VM, and README updates to Configuration, Security and Troubleshooting.

## Capabilities

### New Capabilities
- `bridge-api-auth`: authentication of the bridge's REST API. Covers the full-access and remote bearer tokens, the start-up refusal for non-loopback binds without a token, the wildcard warning and token hygiene in logs.
- `remote-mcp-access`: the MCP server served to a remote MCP client over Streamable HTTP. Covers its bind and authentication rules, the reduced tool set, the use of the remote token toward the bridge, and the configurable bridge URL.

### Modified Capabilities
- `send-guardrails`: adds the remote send profile, which is the remote recipient allowlist (empty means sending is refused) and the remote rate limit with a default. The existing read-only, allowlist and rate-limit rules apply to every caller.
- `message-listeners`: the "Protection of the management endpoints" requirement now relies on the general bearer authentication from `bridge-api-auth`. The listener-specific `WEBHOOK_ADMIN_TOKEN` rule is replaced by it, and the remote token is refused on the listener endpoints.

## Impact

- **Bridge (Go):**
  - New `api_auth.go`, with the token configuration, middleware and start-up checks.
  - `send_guardrails.go`, for the remote profile.
  - `listeners_api.go`, which drops its own token check and keeps the `Origin`, `Content-Type` and `Host` checks.
  - `webhook_config.go` and `main.go`, which wrap every route and add the start-up refusal.
  - New tests in `*_test.go`.
- **MCP server (Python):**
  - `main.py` gets transport selection, the HTTP app with auth and `Origin`/`Host` checks, and the remote tool set.
  - `whatsapp.py` gets the base URL and token from the environment, sent on every bridge call.
  - The `mcp` dependency is upgraded in `pyproject.toml` and `uv.lock`, with new tests.
- **Repository:**
  - A `deploy/` folder with the launchd plist and env examples, using fictitious values only.
  - `.gitignore` entries for local env files.
  - README, `CHANGELOG.md` and `TODO.md` (section 5 marked done).
- **Compatibility:** local stdio use with no new variables behaves exactly as today. Deployments that bind beyond loopback without a token stop starting until they set one.
- **Out of scope:**
  - No public-internet exposure and no wildcard bind for the MCP HTTP server.
  - No token or real phone number in the repository.
  - No commits from `whatsapp-bridge/store/`.
  - No test sends to real people.
