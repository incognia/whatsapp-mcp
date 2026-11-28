# Live check

Run on 2026-11-27 against the user's own bridge, rebuilt from this change, and the remote MCP server started with `deploy/run-with-env.sh`. Requests went to the Mac's Tailscale address, as a remote client sends them. No message was sent to anyone: every send below was refused by the bridge before reaching WhatsApp.

| Check (task 6.2) | Result |
|---|---|
| Bridge with no token variables, loopback, local request without a token | Reached the handler (`400` for an empty download body), as before the change |
| Remote MCP server, request without a token | `401` |
| Remote MCP server, wrong token | `401` |
| Remote MCP server, `Origin` header | `403` |
| `initialize` and `tools/list` with the token | Session opened; exactly the 10 remote tools listed |
| `list_chats` over HTTP | Real chats returned, wrapped in the untrusted-content markers; token absent from the log |
| `send_message` while the bridge had no remote token | `401` from the bridge |
| `send_message` with `WHATSAPP_REMOTE_SEND_ALLOWED` empty | `403` "remote sending is off: WHATSAPP_REMOTE_SEND_ALLOWED is empty" |
| `send_message` to a recipient not on the remote list (list with one group, then with four recipients) | `403` "recipient is not in WHATSAPP_REMOTE_SEND_ALLOWED" |
| `send_file` over HTTP | Not offered ("Unknown tool"); the bridge's own refusal of a remote `media_path` is covered by `TestRemoteSendRules` |
| `WHATSAPP_MCP_BIND=0.0.0.0` | The MCP server refused to start, exit code 1 |
| Remote client on another tailnet device, sending to an allowlisted group | Three text messages sent by the remote client, each approved by the user, appeared in the group with the bridge's own message IDs; a direct message to a person not on the list was refused with `403` |

The task asked for the allowlisted send to go to the user's own chat. It went to an allowlisted group instead, with the user's approval of each text; the user accepted that as the acceptance check, so no further send was made.
