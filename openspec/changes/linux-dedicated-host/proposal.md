# Proposal

## Why

The bridge and the remote MCP server run in two terminals on the user's Mac, so they stop when the Mac sleeps or a terminal closes. The user has a Proxmox host and wants both services on a dedicated machine that stays up, reachable by the Mac and by Muse through Tailscale from any network, and packaged so that they can move to another host later. The repository has no images, provisioning or Linux guide today, and the bridge does not behave well under a service manager.

## What Changes

- **Unattended mode for the bridge.** With `WHATSAPP_REQUIRE_SESSION=true` the bridge never starts linking a device by itself. Without a linked session, or when WhatsApp logs the device out, it exits with a distinct status and says how to link. Today it prints QR codes into the log for three minutes and ends with status `0`, and after a logout it keeps running without receiving anything. The default is unchanged.
- **Container images** for the bridge and the MCP server, built from this repository for `amd64` and `arm64`, with no messages, session or settings inside.
- **Rootless Podman deployment.** Quadlet units run both containers in one pod at boot, with the data in host folders and only the remote MCP port published, on the Tailscale address.
- **Full MCP access over SSH.** A forced command lets one SSH key start the MCP server over stdio in the pod, so local Claude sessions keep every tool. The same key can fetch downloaded media and upload files to send, because `download_media` and `send_file` work with paths on the host, not on the Mac.
- **VM provisioning with Terraform.** A configuration for Proxmox creates the dedicated VM, with example values only, and a script creates the limited Proxmox roles, user and API token it needs.
- **A guide** (`docs/dedicated-host.md`): the Proxmox access, the VM, Tailscale and its access rules, moving the existing session from the Mac, updates, backups, re-linking and going back.

No breaking changes: running everything on one computer works as before.

## Capabilities

### New Capabilities
- `bridge-unattended-mode`: how the bridge behaves under a service manager when there is no linked session or the session ends.
- `container-deployment`: the images and units that run the bridge and the remote MCP server in containers, what they may access and where their data lives.
- `host-provisioning`: the declarative creation of the dedicated VM and what it must not expose or destroy.
- `ssh-mcp-access`: full MCP access from another computer through a restricted SSH key, including media transfer.

### Modified Capabilities

None. The remote HTTP profile, the send guardrails and the bridge authentication keep their requirements.

## Impact

- **Bridge (Go):** a new `unattended.go` with its tests, and small hooks in `main.go` before linking and in the `LoggedOut` handler.
- **Packaging:** `deploy/podman/` (a `Containerfile` with two targets, Quadlet units, host set-up script, env example), `.containerignore`, `deploy/ssh/mcp-entry.sh` and `deploy/terraform/proxmox/`.
- **Tests:** Go tests for unattended mode, pytest cases for the SSH entry script, and a container check that uses a made-up store.
- **Docs:** `docs/dedicated-host.md`, README (Remote access, Configuration, Troubleshooting), `AGENTS.md`, `TODO.md` (#53 and #88) and `CHANGELOG.md`.
- **New tools, only for this deployment:** Podman, and Terraform or OpenTofu with the `bpg/proxmox` provider.
- **User's infrastructure, outside the repository:** the VM, its real Terraform values and state, its Tailscale device and access rules, the moved `store/`, the MCP entry on the Mac, and the address in Muse.
- **Out of scope:** publishing images to a registry, public exposure, a full-access profile over HTTP, and changes to the launchd files.
