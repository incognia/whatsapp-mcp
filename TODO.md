# TODO

Work worth doing in this fork, triaged from the 93 open issues of [lharries/whatsapp-mcp](https://github.com/lharries/whatsapp-mcp/issues) on 2026-10-07. Each item links the upstream issue it comes from. Behaviour changes go through OpenSpec (`/opsx:propose`) as usual.

## 1. Bugs

- [ ] **Documents sent with `send_file` arrive as unnamed `.bin` files** ([#327](https://github.com/lharries/whatsapp-mcp/issues/327)). The bridge sends `application/octet-stream` for anything that is not an image, audio or video, and sets `Title` but not `FileName` on the `DocumentMessage`. Derive the MIME type from the extension (`mime.TypeByExtension`) and set `FileName`.
- [ ] **Timestamps lose their time zone in MCP output** ([#146](https://github.com/lharries/whatsapp-mcp/issues/146)). `messages.db` stores an offset, but `format_message` prints `%Y-%m-%d %H:%M:%S` without it. Return ISO 8601 with the offset, or state the zone once per result.
- [ ] **Interactive and button messages break `list_messages`** ([#45](https://github.com/lharries/whatsapp-mcp/issues/45)). Reproduce with a WhatsApp Business bot; store their text (body, buttons, list title) like other content.
- [ ] **Chat names flip between a name and a phone number after a fresh link** ([#48](https://github.com/lharries/whatsapp-mcp/issues/48)). Probably reduced by the address-book lookup and LID merge; verify on a fresh link and refresh stored names from whatsmeow's contact store when a better one appears.
- [ ] **Images sometimes arrive blank** ([#78](https://github.com/lharries/whatsapp-mcp/issues/78)). Reproduce; the bridge sends no thumbnail, width or height for images, which WhatsApp clients may need for the preview.
- [ ] **Verify group sends** ([#62](https://github.com/lharries/whatsapp-mcp/issues/62), [#58](https://github.com/lharries/whatsapp-mcp/issues/58)): "failed to get device list" with `lid` servers or usync timeouts. Likely fixed by the whatsmeow upgrade (group sends work in daily use); confirm and comment upstream.

## 2. Features

- [ ] **Reply to a specific message** ([#121](https://github.com/lharries/whatsapp-mcp/issues/121)): optional `reply_to` (message ID) on `send_message`, sent as a quoted `ContextInfo`; also show "replying to" in `list_messages`.
- [ ] **Reactions** ([#147](https://github.com/lharries/whatsapp-mcp/issues/147), [#187](https://github.com/lharries/whatsapp-mcp/issues/187)): a `react_to_message` tool, and reactions shown on read (they are currently ignored, which is why they no longer move a chat's time). #187 also covers polls and events; consider those afterwards.
- [ ] **Sender names in results** ([#144](https://github.com/lharries/whatsapp-mcp/issues/144)): add `sender_name` to `list_messages` and `last_sender_name` to chats, resolved once per result (see the N+1 item below).
- [ ] **Group members** ([#66](https://github.com/lharries/whatsapp-mcp/issues/66)): a read-only `get_group_info` tool (name, topic, participants with names, admins) via `GetGroupInfo`.
- [ ] **Voice note transcription** ([#84](https://github.com/lharries/whatsapp-mcp/issues/84), [#289](https://github.com/lharries/whatsapp-mcp/issues/289), duplicate #290): opt-in, local (for example whisper.cpp), never sending audio to a third party by default; store the transcript alongside the message.
- [ ] **Delete a message for everyone, leave a group** ([#90](https://github.com/lharries/whatsapp-mcp/issues/90), [#73](https://github.com/lharries/whatsapp-mcp/issues/73)): destructive and outward-facing, so only behind `@writing_tool()`, the bridge guardrails and read-only mode; lower priority.
- [ ] **Per-chat read allowlist for remote clients**: a remote client (`WHATSAPP_REMOTE_TOKEN`) can read every chat today; the remote profile only limits where it writes. Add an optional read allowlist for the HTTP transport, enforced in the MCP server's read queries, through its own OpenSpec change.
- [ ] **Configurable result limit for `search_contacts`** ([#37](https://github.com/lharries/whatsapp-mcp/issues/37)), currently a fixed constant.
- [ ] **Media metadata** ([#47](https://github.com/lharries/whatsapp-mcp/issues/47)): captions are already stored; consider size, duration and dimensions in `list_messages`.

## 3. Performance (MCP server)

- [ ] **SQLite indexes** ([#278](https://github.com/lharries/whatsapp-mcp/issues/278)) on `messages(chat_jid, timestamp)` and `messages(sender)`, through a versioned migration in `schema.go`; measure the last-message query again afterwards.
- [ ] **Full-text search** ([#280](https://github.com/lharries/whatsapp-mcp/issues/280)): an FTS5 table for `list_messages(query=…)`, ideally accent-insensitive like contact search.
- [ ] **N+1 sender lookups** ([#286](https://github.com/lharries/whatsapp-mcp/issues/286)): `format_message` opens a connection and runs a query per message for the sender name; resolve names once per result.
- [ ] **Reuse connections** ([#287](https://github.com/lharries/whatsapp-mcp/issues/287), [#288](https://github.com/lharries/whatsapp-mcp/issues/288)): one `requests.Session` for bridge calls and a per-thread SQLite connection.

## 4. Operations and tooling

- [ ] **Continuous integration** ([#149](https://github.com/lharries/whatsapp-mcp/issues/149)): GitHub Actions running `go vet`, `go test -race`, `uv run pytest` and `openspec validate --specs --strict` on pushes and pull requests.
- [ ] **Run the bridge in the background** ([#88](https://github.com/lharries/whatsapp-mcp/issues/88)): documented launchd and systemd units, and a clear log line or notification when the session needs re-linking.
- [ ] **Upgrade the `mcp` package** ([#83](https://github.com/lharries/whatsapp-mcp/issues/83)), pinned at 1.6.0; check FastMCP changes against the tool tests.
- [ ] **Desktop extension** ([#87](https://github.com/lharries/whatsapp-mcp/issues/87)): a `manifest.json` so Claude Desktop can install the MCP server in one step.
- [ ] **Linux installation notes** ([#53](https://github.com/lharries/whatsapp-mcp/issues/53)): packages needed on Ubuntu 24.04 (Go, a C compiler for CGO, uv, FFmpeg) in the README.
- [ ] **Shareable pairing link** ([#140](https://github.com/lharries/whatsapp-mcp/issues/140)): optionally print the pairing code as a URL besides the terminal QR code.

## 5. Remote access for Muse via Tailscale (Option 2)

Goal: let Muse (an MCP client running on another machine, in a cloud VM) read and, only when explicitly enabled, send WhatsApp through the bridge running on this Mac, over Tailscale only. No exposure to the LAN or the public internet. Behaviour changes go through OpenSpec (`/opsx:propose`) as usual; repository text is English (UK).

Status (2026-11-27): implemented by the OpenSpec change `muse-remote-access` (`openspec/changes/muse-remote-access/`), with option (b): the MCP server is served over Streamable HTTP on the Mac's Tailscale address, and the bridge stays on loopback. Two tokens instead of one (`WHATSAPP_API_TOKEN` full access, `WHATSAPP_REMOTE_TOKEN` restricted), because one token cannot let local Claude send anywhere while the remote client only reaches an allowlist; remote sending is closed by default (`WHATSAPP_REMOTE_SEND_ALLOWED`) instead of starting in read-only mode. Muse can also run on this Mac: then Tailscale is optional (see the README, "Remote access over Tailscale"). Still open: archiving the change. launchd is not used: macOS does not let launchd agents read iCloud Drive, where this clone lives, so the bridge and the remote MCP server run from a terminal.

Context for the implementer (Claude): the bridge (`whatsapp-bridge/`, Go) currently serves a REST API on `127.0.0.1:8080` with no auth (`BIND_ADDR`, default `127.0.0.1`, in `webhook_config.go`; `startRESTServer` in `main.go`). Only the listener endpoints require `WEBHOOK_ADMIN_TOKEN` when not bound to loopback (`listeners_api.go`); `/api/send`, `/api/download` and `/api/history/backfill` have no auth at all. The MCP server (`whatsapp-mcp-server/whatsapp.py`, `WHATSAPP_API_BASE_URL = "http://localhost:8080/api"`) reads `store/messages.db` directly for reads and calls the bridge REST API only for sends, downloads, backfill and listeners, so a remote client cannot read chats/messages through the REST API today. Muse joins the user's tailnet as a client-only device (`muse`) and reaches private TCP services through its built-in proxy (port 3130); it cannot run the bridge or read this Mac's SQLite directly.

- [x] **Auth on every REST endpoint**: add a bearer token for all bridge REST endpoints (new `WHATSAPP_API_TOKEN`, or extend `WEBHOOK_ADMIN_TOKEN` to every endpoint if that is cleaner -- decide in the OpenSpec proposal and keep one token, not two, if possible). Loopback without a token keeps working for local Claude; any non-loopback bind requires the token, checked with a constant-time compare, returning `401` without it and refusing to start (or refusing every request) with a clear log line when `BIND_ADDR` is not loopback and no token is set. Never log the token. Add tests for missing/wrong token on `/api/send`, `/api/download`, `/api/history/backfill` and `/api/listeners`.
- [x] **Bind to the Tailscale IP only, never `0.0.0.0`**: document and verify `BIND_ADDR=<Mac Tailscale IPv4, 100.x>` (from `tailscale ip -4` on the Mac), not `0.0.0.0`, which would also expose the API to the LAN. Log the bind address at start-up (with token presence as `<redacted>`/present, never the value) and warn when `BIND_ADDR` is `0.0.0.0`. Add a test for `restBindAddr` / loopback detection.
- [x] **Read endpoints for a remote client (choose one in the proposal, implement only that one)**: (a) preferred: add read-only REST endpoints to the bridge reusing `MessageStore` -- `GET /api/chats`, `GET /api/chats/{jid}/messages` (paginated, newest first), `GET /api/contacts/search` -- with the same pagination and untrusted-content handling as the MCP tools, behind the same bearer token; or (b) add a Streamable HTTP transport to the MCP server bound to the Tailscale IP with bearer auth, so a remote MCP client can call `list-tools`/`call-tool`. Do not do both. Record the choice and its trade-offs in the OpenSpec design.
- [x] **Make the MCP server's bridge URL configurable**: read `WHATSAPP_API_BASE_URL` from the environment in `whatsapp-mcp-server/whatsapp.py` (default `http://localhost:8080/api`), so local Claude keeps working unchanged and a remote client can point at the Tailscale address.
- [x] **Run the bridge in the background on macOS**: add a launchd unit (see also section 4, "Run the bridge in the background") that starts the built bridge at login, keeps it alive, passes env vars from a local file that is never committed, and logs to `~/Library/Logs/whatsapp-bridge.log`; document start/stop/restart and how to tell when the session needs re-linking (QR scan, ~20 days).
- [x] **Tailscale setup docs (README)**: install Tailscale on the Mac, get its tailnet IP, join Muse's VM to the same tailnet, verify with a single read-only request through the Tailscale proxy (for example `GET /api/listeners` with the bearer token), and note that the first request to each exact tailnet address needs approval in Muse.
- [x] **Remote guardrails on by default**: document starting with `WHATSAPP_READ_ONLY=true` (bridge and MCP server), then opting in to sends only with `WHATSAPP_SEND_ALLOWED=<phone numbers/JIDs>`, `WHATSAPP_SEND_RATE=10/60` and `WHATSAPP_MEDIA_ROOTS=<folder>`; keep `WEBHOOK_ALLOWED_HOSTS` unset (local/private webhooks only) unless a specific host is needed. Never store the token, allowlist or any real phone number in the repo, TODO, specs or CHANGELOG -- use fictitious values (`5215500000001`, `120363000000000000@g.us`).
- [x] **Tests, specs and docs**: OpenSpec change, `go vet ./...`, `go test -race ./...`, `uv run pytest`, `openspec validate --strict`; live-check checklist (read-only `list_chats` via Tailscale, send refused `403` in read-only mode, send allowed only to an allowlisted number, missing token `401`, `BIND_ADDR=0.0.0.0` warning); update README Configuration, Security and Troubleshooting and add a CHANGELOG entry.

Non-goals: no public-internet exposure, no `0.0.0.0` bind, no token or real phone number in the repo, no commit of `whatsapp-bridge/store/`, no test sends to real people without the user's go-ahead on recipient and text.

User steps (not code, do not implement in the repo): verify the local clone's remote is `incognia/whatsapp-mcp` (`git remote -v` in `/Users/incognia/Code/GitHub/lharries/whatsapp-mcp`); update the Claude Code MCP config to point at that clone if it still points at `lharries/whatsapp-mcp`; generate the API token locally and put it in the launchd env file only; join Muse's VM to the tailnet and approve it.

## Already handled in this fork

Commented upstream with the fixing commit: #9, #94, #97, #164, #198, #215, #220, #222, #225, #241, #266, #282, #344. Also solved here, not commented: the remaining 405 and `context.Context` duplicates (#109, #124, #136, #153, #154, #170, #192, #216, #237), sending policy (#218, covered by the guardrails) and the private security contact (#57, #129, now private vulnerability reporting).

## Not taken

Installation and support questions about the original setup (#18, #19, #20, #21, #23, #35, #36, #38, #39, #40, #41, #43, #44, #46, #63, #65, #70, #80, #85, #86), questions about the project's status (#126, #151, #263: could be answered with a pointer to this fork), marketplace and scanner promotions (#51, #204, #214, #246, #247, #309), issues about other software built on top (#238, #310), requests out of scope for this fork (#52, #64, #69, #123) and empty or unrelated posts (#108, #285, #297).
