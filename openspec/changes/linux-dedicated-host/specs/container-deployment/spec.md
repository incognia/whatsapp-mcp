# Spec Delta

## Purpose

Packages the bridge and the remote MCP server as containers that keep running on a dedicated host, hold no personal data in their images, and can be moved to another host with their data folders.

## ADDED Requirements

### Requirement: Images without personal data
The repository SHALL provide a build for a bridge image and an MCP server image on `amd64` and `arm64`. The images SHALL contain no file from `store/`, no env file and no token, even when the build runs in a clone that holds them.

#### Scenario: Build in a clone in use
- **WHEN** the images are built in a clone that has `whatsapp-bridge/store/` and an env file
- **THEN** neither image contains those files in any layer

### Requirement: Data outside the containers
The session, the history, the uploaded files and the settings SHALL live in host folders given to the containers. Removing and recreating the containers SHALL NOT lose them or require linking again.

#### Scenario: Containers recreated
- **WHEN** both containers are removed and started again from new images
- **THEN** the bridge uses the same session and history

#### Scenario: Move to another host
- **WHEN** the services are stopped, the data folders are copied to another host and the units are started there
- **THEN** the bridge runs with the same session without a QR code

### Requirement: Services start without a login session
The repository SHALL provide units that start both containers at boot, with no user logged in, and restart them after a failure. The bridge SHALL run in unattended mode and SHALL NOT be restarted after exit status `78`.

#### Scenario: Host reboot
- **WHEN** the host reboots with a linked session
- **THEN** both services come up without a login and a remote client can list chats

#### Scenario: Tailscale not ready at boot
- **WHEN** the services start before the Tailscale address exists
- **THEN** the bridge runs, and the remote MCP server answers once the address is available

#### Scenario: Linking needed
- **WHEN** the bridge exits with status `78`
- **THEN** its unit stays failed and is not restarted until a person starts it

### Requirement: Least privilege
The containers SHALL run under an unprivileged host user, without root inside, without added capabilities and with a read-only root file system. The remote MCP container SHALL NOT be able to write to the store, and the store SHALL be unreadable to other unprivileged users of the host.

#### Scenario: Remote MCP container tries to write
- **WHEN** a process in the remote MCP container writes to the store
- **THEN** the write is refused

#### Scenario: Other user on the host
- **WHEN** another unprivileged user tries to read `messages.db`
- **THEN** access is denied

### Requirement: Network exposure limited to the tailnet
With the provided units, the bridge's REST API SHALL be reachable only from the pod, and the remote MCP server only on the host's Tailscale address. The existing checks of token, `Host` and `Origin` SHALL apply unchanged.

#### Scenario: Request from the local network
- **WHEN** a computer on the same local network, outside the tailnet, connects to ports `8080` and `8765` of the host
- **THEN** neither port answers

#### Scenario: Request through Tailscale
- **WHEN** a client on the tailnet calls the published address with the remote token
- **THEN** it gets the restricted tool set of the HTTP transport

### Requirement: Same time zone as the history
The containers SHALL use the time zone named in the settings, and the bridge container SHALL refuse to start when none is named.

#### Scenario: Zone missing
- **WHEN** the bridge container starts without a time zone in its settings
- **THEN** it exits with an error that names the missing setting, before opening the store
