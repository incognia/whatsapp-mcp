# remote-mcp-access Specification

## Purpose

Serves the WhatsApp MCP tools to a remote MCP client, such as Muse on the user's tailnet, over Streamable HTTP, with its own authentication, a reduced tool set and the bridge's remote profile behind it.

## Requirements

### Requirement: Transport selection
The MCP server SHALL use stdio by default. With `WHATSAPP_MCP_TRANSPORT=http` it SHALL serve MCP over Streamable HTTP on `WHATSAPP_MCP_BIND` and `WHATSAPP_MCP_PORT` (default port `8765`). Any other transport value SHALL stop the server at start-up with an error naming the variable.

#### Scenario: Default stays stdio
- **WHEN** the MCP server starts with no transport variable
- **THEN** it serves MCP over stdio exactly as today

#### Scenario: Unknown transport
- **WHEN** the MCP server starts with `WHATSAPP_MCP_TRANSPORT=sse`
- **THEN** it exits with an error naming `WHATSAPP_MCP_TRANSPORT`

### Requirement: Explicit, non-wildcard bind
In HTTP mode, `WHATSAPP_MCP_BIND` SHALL be required and SHALL be a single IP address. The server SHALL refuse to start when it is missing, is a wildcard (`0.0.0.0` or `::`) or is not an IP address.

#### Scenario: Wildcard refused
- **WHEN** the MCP server starts with `WHATSAPP_MCP_TRANSPORT=http` and `WHATSAPP_MCP_BIND=0.0.0.0`
- **THEN** it exits with an error and listens on no port

#### Scenario: Tailscale address accepted
- **WHEN** it starts with `WHATSAPP_MCP_BIND=100.64.0.10` and a remote token set
- **THEN** it listens only on `100.64.0.10:8765`

### Requirement: Bearer authentication for remote clients
In HTTP mode, `WHATSAPP_REMOTE_TOKEN` SHALL be required at start-up. Every HTTP request SHALL present it as `Authorization: Bearer <token>`, compared in constant time, or be answered `401` without reaching any tool. The token SHALL never be logged.

#### Scenario: Missing token at start-up
- **WHEN** the MCP server starts in HTTP mode without `WHATSAPP_REMOTE_TOKEN`
- **THEN** it exits with an error and listens on no port

#### Scenario: Request without a token
- **WHEN** a client posts an MCP initialise request with no `Authorization` header
- **THEN** the server answers `401` and starts no session

### Requirement: Browser and rebinding protection
In HTTP mode, the server SHALL answer `403` to any request carrying an `Origin` header, and to any request whose `Host` header, with or without its port, is neither the bind address nor a name listed in `WHATSAPP_MCP_ALLOWED_HOSTS` (comma-separated exact host names, such as the Mac's Tailscale MagicDNS name). An entry that is not a valid host name, including a wildcard, SHALL stop the server at start-up.

#### Scenario: Request from a web page
- **WHEN** a request with the right token carries `Origin: https://evil.example`
- **THEN** the server answers `403`

#### Scenario: Foreign Host
- **WHEN** a request with the right token carries `Host: wa.attacker.example:8765`
- **THEN** the server answers `403`

#### Scenario: Listed MagicDNS name
- **WHEN** the server runs with `WHATSAPP_MCP_ALLOWED_HOSTS=mac.tailnet-0000.ts.net` and a request with the right token carries `Host: mac.tailnet-0000.ts.net:8765`
- **THEN** the request is served, and requests to the bind address keep working

#### Scenario: Wildcard entry refused
- **WHEN** the server starts in HTTP mode with `WHATSAPP_MCP_ALLOWED_HOSTS=*.ts.net`
- **THEN** it exits with an error naming `WHATSAPP_MCP_ALLOWED_HOSTS`

### Requirement: Remote tool set
In HTTP mode, the server SHALL offer the read tools, `request_chat_history` and a text-only `send_message`, and SHALL NOT offer `send_file`, `send_audio_message`, `download_media` or any listener tool. With `WHATSAPP_READ_ONLY` set it SHALL also drop `send_message`. Read tools SHALL keep the untrusted-content markers and server instructions.

#### Scenario: Tools listed over HTTP
- **WHEN** an authenticated remote client lists tools
- **THEN** it sees the read tools, `request_chat_history` and `send_message`, and no file, audio, download or listener tool

#### Scenario: Message text still wrapped
- **WHEN** a remote client calls `list_messages`
- **THEN** each message's text is between the untrusted-content markers, as over stdio

### Requirement: Remote calls use the remote profile
In HTTP mode, every call the MCP server makes to the bridge SHALL carry `WHATSAPP_REMOTE_TOKEN` as its bearer token, so the bridge applies its remote profile and remote send rules, whatever full-access token is in the environment.

#### Scenario: Send to a recipient not allowed remotely
- **WHEN** a remote client calls `send_message` to a recipient missing from `WHATSAPP_REMOTE_SEND_ALLOWED`
- **THEN** the tool returns `success: false` with the bridge's `403` reason and nothing is sent

### Requirement: Configurable bridge address and token
The MCP server SHALL read the bridge's base URL from `WHATSAPP_API_BASE_URL` (default `http://127.0.0.1:8080/api`). Outside HTTP mode, when `WHATSAPP_API_TOKEN` (or `WEBHOOK_ADMIN_TOKEN`) is set, it SHALL send it as a bearer token on every bridge call, not only listener calls.

#### Scenario: Custom base URL
- **WHEN** the MCP server runs with `WHATSAPP_API_BASE_URL=http://127.0.0.1:9090/api` and a client calls `send_message`
- **THEN** the request goes to `http://127.0.0.1:9090/api/send`

#### Scenario: Token on every call
- **WHEN** the MCP server runs over stdio with `WHATSAPP_API_TOKEN` set and a client calls `download_media`
- **THEN** the download request carries that bearer token
