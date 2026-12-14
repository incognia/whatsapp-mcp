# Spec Delta

## Purpose

Makes the bridge safe to run under a service manager: it never links a device on its own, and it stops with a recognisable status when a person has to link it again.

## ADDED Requirements

### Requirement: Opt-in unattended mode
The bridge SHALL run unattended when `WHATSAPP_REQUIRE_SESSION` is `true` or `1`, and SHALL report at start-up whether the mode is on. With any other value, or none, linking and logout SHALL behave as they do without this capability.

#### Scenario: Default keeps interactive linking
- **WHEN** the bridge starts without `WHATSAPP_REQUIRE_SESSION` and without a linked session
- **THEN** it shows a QR code to link, as before

### Requirement: No linking in unattended mode
In unattended mode, when the store has no linked session, the bridge SHALL exit with status `78` before contacting WhatsApp. It SHALL print no QR code, and its message SHALL say that the device must be linked from a terminal and name the store in use.

#### Scenario: Service started with an empty store
- **WHEN** the bridge starts with `WHATSAPP_REQUIRE_SESSION=true` and a store with no linked session
- **THEN** it exits with status `78`, prints no QR code and contacts no WhatsApp server

#### Scenario: Service started with a linked session
- **WHEN** the bridge starts with `WHATSAPP_REQUIRE_SESSION=true` and a linked session
- **THEN** it connects and serves the REST API as usual

### Requirement: Logout stops the unattended bridge
In unattended mode, when WhatsApp logs the device out, the bridge SHALL shut down cleanly and exit with status `78`, with a message that the device must be linked again. It SHALL keep the stored messages.

#### Scenario: Device removed from the phone
- **WHEN** the user removes the linked device on the phone while the unattended bridge runs
- **THEN** the bridge exits with status `78` and the message history stays in the store

#### Scenario: Temporary network loss
- **WHEN** the connection to WhatsApp drops without a logout
- **THEN** the bridge keeps running and reconnects
