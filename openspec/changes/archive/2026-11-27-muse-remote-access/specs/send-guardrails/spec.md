# Spec Delta

## ADDED Requirements

### Requirement: Remote recipient allowlist, closed by default
A send made with the remote token SHALL be refused with `403` unless its recipient, after the normalisation and LID resolution used for storing messages, is listed in `WHATSAPP_REMOTE_SEND_ALLOWED`. When that variable is unset or empty, every remote send SHALL be refused. This check SHALL apply on top of `WHATSAPP_SEND_ALLOWED`, never instead of it.

#### Scenario: Remote sending off by default
- **WHEN** `WHATSAPP_REMOTE_SEND_ALLOWED` is not set and a client sends with the remote token to `5215500000001`
- **THEN** the bridge answers `403`, naming `WHATSAPP_REMOTE_SEND_ALLOWED`, and sends nothing

#### Scenario: Allowed shop bot
- **WHEN** `WHATSAPP_REMOTE_SEND_ALLOWED=5215500000001` and a client sends text with the remote token to `5215500000001`
- **THEN** the message is sent

#### Scenario: Both lists must allow
- **WHEN** `WHATSAPP_SEND_ALLOWED=5215500000002` and `WHATSAPP_REMOTE_SEND_ALLOWED=5215500000001`, and a remote send goes to `5215500000001`
- **THEN** the bridge answers `403`

#### Scenario: Local sends unaffected
- **WHEN** `WHATSAPP_REMOTE_SEND_ALLOWED` is not set and a local client without a token sends on loopback to `5215500000009`
- **THEN** the message is sent as today

### Requirement: Remote send rate limit
Remote sends SHALL be limited by `WHATSAPP_REMOTE_SEND_RATE`, written like `WHATSAPP_SEND_RATE` and defaulting to `10/60` when unset. Over the limit, the bridge SHALL answer `429` with `Retry-After` without contacting WhatsApp. This limit SHALL count only remote sends and SHALL apply together with `WHATSAPP_SEND_RATE`.

#### Scenario: Default remote limit
- **WHEN** `WHATSAPP_REMOTE_SEND_RATE` is not set and a remote client makes 11 allowed sends within one minute
- **THEN** the first 10 are sent and the 11th is answered `429` with `Retry-After`

### Requirement: Remote sends carry no file
A send made with the remote token that includes a `media_path` SHALL be refused with `403`, without reading the file.

#### Scenario: Remote file send
- **WHEN** a client sends with the remote token to an allowed recipient with `media_path` set
- **THEN** the bridge answers `403`, reads no file and sends nothing
