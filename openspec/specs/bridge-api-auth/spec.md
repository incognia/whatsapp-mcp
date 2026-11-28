# bridge-api-auth Specification

## Purpose

Authenticates every request to the bridge's REST API, so that only the user's own MCP servers can send, download or manage listeners, and a restricted remote caller gets a narrower profile than a local one.

## Requirements

### Requirement: Full-access token on every endpoint
When `WHATSAPP_API_TOKEN` (or, as an alias, `WEBHOOK_ADMIN_TOKEN`) is set, every REST endpoint SHALL require `Authorization: Bearer <token>` and SHALL answer `401` without a valid token, before doing any other work. Tokens SHALL be compared in constant time. When both variables are set to different values, the bridge SHALL refuse to start.

#### Scenario: Send without a token
- **WHEN** `WHATSAPP_API_TOKEN` is set and a client calls `/api/send` with no `Authorization` header
- **THEN** the bridge answers `401`, sends nothing and stores nothing

#### Scenario: Download with a wrong token
- **WHEN** `WHATSAPP_API_TOKEN` is set and a client calls `/api/download` with a different bearer token
- **THEN** the bridge answers `401` and reads no media

#### Scenario: Valid token
- **WHEN** `WHATSAPP_API_TOKEN` is set and a client calls `/api/history/backfill` with that token
- **THEN** the request is processed as today

#### Scenario: Legacy variable
- **WHEN** only `WEBHOOK_ADMIN_TOKEN` is set and a client calls `/api/send` with that token
- **THEN** the request is processed as if `WHATSAPP_API_TOKEN` held the same value

### Requirement: Loopback without a token stays open
When no full-access token is set and the API is bound to a loopback address, requests without an `Authorization` header SHALL keep full access, so a local MCP server works unchanged.

#### Scenario: Local send with no configuration
- **WHEN** the bridge runs with the default `BIND_ADDR` and no token variables, and a local client calls `/api/send`
- **THEN** the message is sent as today

### Requirement: Non-loopback bind needs a token
When `BIND_ADDR` is not a loopback address and no full-access token is set, the bridge SHALL refuse to start, with a log line naming `BIND_ADDR` and `WHATSAPP_API_TOKEN`. A wildcard address (`0.0.0.0` or `::`) SHALL also log a warning that the API is reachable from every network the Mac is on.

#### Scenario: LAN bind without a token
- **WHEN** the bridge starts with `BIND_ADDR=0.0.0.0` and no token variables
- **THEN** the bridge exits with an error and serves no requests

#### Scenario: Tailnet bind with a token
- **WHEN** the bridge starts with `BIND_ADDR=100.64.0.10` and `WHATSAPP_API_TOKEN` set
- **THEN** the bridge starts and every endpoint requires the token

### Requirement: Remote token with a restricted profile
When `WHATSAPP_REMOTE_TOKEN` is set, requests presenting it SHALL be accepted with a restricted profile: sending follows the remote rules of the `send-guardrails` capability, media download and history backfill work, and every listener endpoint answers `403`. The remote token SHALL be at least 32 characters, SHALL differ from the full-access token, and a violation SHALL stop the bridge at start-up.

#### Scenario: Remote token on the listener endpoints
- **WHEN** a client lists listeners with the remote token
- **THEN** the bridge answers `403` and returns no listener

#### Scenario: Remote token too short
- **WHEN** the bridge starts with a 16-character `WHATSAPP_REMOTE_TOKEN`
- **THEN** the bridge exits with an error naming the minimum length

#### Scenario: Remote token on loopback with no full-access token
- **WHEN** the bridge runs on loopback with only `WHATSAPP_REMOTE_TOKEN` set and a client presents it
- **THEN** the request gets the restricted profile, not full access

### Requirement: Tokens never logged
The bridge SHALL NOT write any token value to its logs or responses. At start-up it SHALL log the bind address and whether each token is set (`present` or `absent`).

#### Scenario: Start-up line
- **WHEN** the bridge starts with both tokens set
- **THEN** the log shows the bind address and `api_token=present remote_token=present`, and no token value appears in the log
