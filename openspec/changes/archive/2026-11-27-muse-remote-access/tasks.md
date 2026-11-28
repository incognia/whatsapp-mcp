# Tasks

## 1. Bridge authentication (`bridge-api-auth`)

- [x] 1.1 Add `api_auth.go`:
  - Token configuration: `WHATSAPP_API_TOKEN`, with `WEBHOOK_ADMIN_TOKEN` as an alias, and `WHATSAPP_REMOTE_TOKEN`.
  - Start-up validation: alias conflict, remote token at least 32 characters, different tokens, and a non-loopback bind without a full-access token.
  - Verify with table tests in `api_auth_test.go` for every refusal and the accepted configurations.
- [x] 1.2 Add the `requireAuth` wrapper, which resolves each request to `full`, `remote` or `none` (`none` only on loopback without a full-access token), compares tokens in constant time, answers `401` and puts the profile in the request context. Verify with `httptest` cases from the spec: send without a token, download with a wrong token, a valid token, the legacy variable, a local send with no configuration, and the remote token on loopback.
- [x] 1.3 In `startRESTServer`, register every route through a helper that applies `requireAuth`, and call the start-up validation before listening, exiting on error.
  - Log the bind address with `api_token`/`remote_token` set to `present`/`absent`, and a warning for `0.0.0.0` or `::`.
  - Verify with a test that walks the registered routes and checks each one answers `401` without a token when a token is set, plus a log-format test showing no token value.
- [x] 1.4 Remove the token logic from `requireLocalAdmin` in `listeners_api.go`, keep its `Origin`, `Content-Type` and `Host` checks, and refuse the remote profile with `403`. Also remove the old non-loopback warning in `setupListeners`. Verify that the updated `TestListenerEndpointProtection` covers the remote token refused and the legacy token accepted.
- [x] 1.5 Document `WHATSAPP_API_TOKEN`, `WHATSAPP_REMOTE_TOKEN` and the start-up refusal in the README Configuration and Security sections, replacing the `BIND_ADDR` line that says the API has no authentication. Verify that the README table lists each variable with its default.

## 2. Remote send profile (`send-guardrails`)

- [x] 2.1 Extend `sendGuardConfig` with `WHATSAPP_REMOTE_SEND_ALLOWED` (parsed like `WHATSAPP_SEND_ALLOWED`) and `WHATSAPP_REMOTE_SEND_RATE` (parsed like `WHATSAPP_SEND_RATE`, default `10/60`), and include them in the start-up summary line. Verify with parsing tests for empty, valid and invalid values.
- [x] 2.2 Make `newSendHandler` and `sendGuard` apply the remote checks after the global ones when the request profile is `remote`:
  - Empty remote list → `403`.
  - Recipient not listed → `403`.
  - `media_path` set → `403`, without reading the file.
  - Separate remote rate window → `429` with `Retry-After`.
  - Verify with tests for every scenario in the `send-guardrails` delta, including both lists having to allow and local sends being unaffected.
- [x] 2.3 Document the remote send variables in the README Configuration and Security sections, using fictitious numbers only. Verify with `rg -n "52155000000" README.md`: only fictitious values appear.

## 3. MCP server: bridge address and token (`remote-mcp-access`, configurable address)

- [x] 3.1 In `whatsapp.py`, read `WHATSAPP_API_BASE_URL` (default `http://127.0.0.1:8080/api`) and send the bearer token on every bridge call through one helper (`WHATSAPP_API_TOKEN`, else `WEBHOOK_ADMIN_TOKEN`; in HTTP mode, `WHATSAPP_REMOTE_TOKEN`). Verify with pytest using a mocked `requests` that checks the URL and the `Authorization` header for send, download, backfill and listeners.
- [x] 3.2 Document `WHATSAPP_API_BASE_URL` and the MCP-side token variables in the README Configuration table. Verify that the table and the code defaults match.

## 4. MCP server: Streamable HTTP transport (`remote-mcp-access`)

- [x] 4.1 Upgrade `mcp` in `pyproject.toml` and `uv.lock` to a 1.x release that provides `FastMCP.streamable_http_app()`. Verify that `uv run pytest` passes unchanged before any HTTP code is added, and record the version in the CHANGELOG bullet.
- [x] 4.2 Add transport selection (`WHATSAPP_MCP_TRANSPORT`, `WHATSAPP_MCP_BIND`, `WHATSAPP_MCP_PORT`) with start-up refusals: unknown transport, missing, wildcard or non-IP bind, and HTTP mode without `WHATSAPP_REMOTE_TOKEN`. Verify with pytest on the validation function for each refusal and the accepted case.
- [x] 4.3 Add the ASGI middleware: bearer check (`401`), `Origin` refused (`403`), `Host` limited to the bind address (`403`), all before any MCP handling, with no token in the logs. Verify with Starlette `TestClient` cases for each scenario of the spec's authentication and rebinding requirements.
- [x] 4.4 Register the remote tool set by extending `writing_tool()` with a `remote_safe` flag:
  - Over HTTP: read tools, `request_chat_history` and `send_message` (text only).
  - Not over HTTP: `send_file`, `send_audio_message`, `download_media` and the listener tools.
  - `WHATSAPP_READ_ONLY` also drops `send_message`.
  - Verify with a tool-listing test in HTTP mode, with and without read-only, and a test that `list_messages` output keeps the markers.
- [x] 4.5 Run the HTTP app with uvicorn on the bind address and port. Verify with a local smoke test on `127.0.0.1` that an authenticated MCP `initialize` and `tools/list` succeed and an unauthenticated one gets `401`, without contacting WhatsApp.

## 5. Operations: launchd and Tailscale

- [x] 5.1 Add the deployment files and the ignore rule:
  - `deploy/env.example`: every variable, fictitious values, comments.
  - `deploy/run-with-env.sh`: sources `~/Library/Application Support/whatsapp-mcp/env`, refuses a file that is not mode `0600`, then `exec`s.
  - `deploy/launchd/com.example.whatsapp-bridge.plist.example` and `com.example.whatsapp-mcp-remote.plist.example`, with `KeepAlive` and logs in `~/Library/Logs/`.
  - A `.gitignore` entry for `*.env` and `deploy/env`.
  - Verify that `plutil -lint` passes on both plists, `shellcheck` passes on the script, and `git check-ignore deploy/env` ignores it.
- [ ] 5.2 Write the README "Remote access over Tailscale" section:
  - Install Tailscale on the Mac and get the address with `tailscale ip -4`.
  - Join the Muse VM to the tailnet and approve it, and note that Muse asks for approval on the first request to each tailnet address.
  - Create the env file with `chmod 600`, and load and unload the units.
  - Start with remote sending off and check read-only access from Muse; only then add the shop bot's number.
  - Rotate the remote token, and tell when the session needs re-linking (QR, about 20 days).
  - Warn about iCloud ("Keep Downloaded") and document the known limitation with interactive bot messages (upstream #45).
  - Verify that every command in the section runs as written on the Mac, or is marked as run on the VM.
- [x] 5.3 Add a Troubleshooting entry for `401`, `403` (remote list empty) and the bind failing when Tailscale is down. Verify that each entry names the variable to check.

## 6. Integration checks and release notes

- [x] 6.1 Run `go vet ./...`, `go test -race ./...` (bridge), `uv run pytest` (MCP server) and `openspec validate muse-remote-access --strict`. Verify that all pass, and report any failure with its output.
- [x] 6.2 Live check with the user's go-ahead, after they stop their own bridge or using it on `127.0.0.1:8080`:
  - Remote `list_chats` over HTTP works.
  - A remote send with the list empty gets `403` (refused before WhatsApp).
  - A remote file send gets `403`.
  - A missing token gets `401`.
  - The MCP server refuses `WHATSAPP_MCP_BIND=0.0.0.0` at start.
  - A send to an allowlisted recipient is done only to the user's own chat and with their approval of the text.
  - Verify by recording each result in the change's notes.
- [x] 6.3 Add the CHANGELOG bullets in the current Mexico City date block (`feat:`, `docs:`, and one **BREAKING** bullet for the non-loopback refusal), and mark `TODO.md` section 5 as done. Verify that the CHANGELOG diff only inserts lines.

## 7. Host names for the remote client (follow-up)

- [x] 7.1 Add `WHATSAPP_MCP_ALLOWED_HOSTS` to the transport settings and accept those exact names in the `Host` check and in the SDK's allowed hosts, refusing invalid or wildcard entries at start-up. Verify with pytest: a listed name is served, a foreign one is refused, a wildcard entry stops the server.
- [x] 7.2 Document the variable (README Configuration and remote setup, `deploy/env.example`), and the user's explicit per-chat delegation in the operating contract. Verify the README table lists the variable.

## Workflow follow-up

- Archive the change with `/opsx:archive` once the user has reviewed it, so its specs move into `openspec/specs/`.
- Commit through `/changelogger` and `/commit` only when the user asks.
