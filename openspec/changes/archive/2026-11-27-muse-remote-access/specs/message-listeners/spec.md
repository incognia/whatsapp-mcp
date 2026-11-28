# Spec Delta

## MODIFIED Requirements

### Requirement: Protection of the management endpoints
Besides the general authentication of the `bridge-api-auth` capability, the listener endpoints SHALL refuse requests that a web browser could forge or that a restricted caller must not make:
- Requests carrying an `Origin` header SHALL be refused with `403`.
- Requests with a body SHALL be refused with `415` unless `Content-Type` is `application/json`.
- Requests whose `Host` header is not a loopback name or address, or the configured bind address, SHALL be refused with `403`.
- Requests authenticated with the remote token SHALL be refused with `403`.

Bearer-token checking, including `WEBHOOK_ADMIN_TOKEN` as an alias of `WHATSAPP_API_TOKEN` and the start-up refusal of a non-loopback bind without a token, is defined by `bridge-api-auth` and applies to every endpoint.

#### Scenario: Cross-site request refused
- **WHEN** a web page in the user's browser posts a listener to `http://127.0.0.1:8080/api/listeners` with `Content-Type: text/plain`
- **THEN** the bridge refuses it and stores nothing

#### Scenario: Token required on a LAN binding
- **WHEN** the bridge is started with `BIND_ADDR=0.0.0.0` and no `WHATSAPP_API_TOKEN` or `WEBHOOK_ADMIN_TOKEN`
- **THEN** the bridge refuses to start, so no listener can be created

#### Scenario: Valid token accepted
- **WHEN** `WEBHOOK_ADMIN_TOKEN` is set and a local client presents it as a bearer token
- **THEN** the request is processed normally

#### Scenario: Remote token refused
- **WHEN** `WHATSAPP_REMOTE_TOKEN` is set and a client creates a listener with it
- **THEN** the bridge answers `403` and stores nothing

### Requirement: Listener management through MCP tools
The MCP server SHALL offer the tools `create_listener`, `list_listeners`, `delete_listener`, `set_listener_enabled` and `test_listener`, which call the bridge's listener endpoints and return their result, including validation errors, as structured data. They SHALL authenticate to the bridge as every other bridge call does (see `remote-mcp-access`, "Configurable bridge address and token"). The tools SHALL accept phone numbers and JIDs for chats and senders exactly as the REST API does.

#### Scenario: Create a listener from an MCP client
- **WHEN** an MCP client calls `create_listener` with `name: "Ana"`, `senders: ["5215512345678"]` and `webhook_url: "http://127.0.0.1:5678/webhook/wa"`
- **THEN** the tool returns `success: true` with the new listener's `id`, and the listener appears in `list_listeners`

#### Scenario: Validation errors reach the MCP client
- **WHEN** an MCP client calls `create_listener` with an invalid regex
- **THEN** the tool returns `success: false` with the bridge's `errors` list, and nothing is stored

#### Scenario: Disable from an MCP client
- **WHEN** an MCP client calls `set_listener_enabled` with `enabled: false`
- **THEN** the listener stops firing and `list_listeners` shows it disabled
