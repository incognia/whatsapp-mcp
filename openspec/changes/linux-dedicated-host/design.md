# Design

## Context

See `proposal.md` (Why). What shapes the approach:

- **The MCP server reads the store from disk.** `whatsapp.py` opens `../whatsapp-bridge/store/messages.db` and `whatsapp.db` relative to its own file, and the bridge uses the `store/` next to its binary. Both need the same folder on the same host.
- **The HTTP transport is restricted on purpose.** It offers no media download, file sends or listeners, and sends only to the remote allowlist. It suits Muse, not the user's own Claude sessions.
- **The HTTP server refuses to listen on every address** (`0.0.0.0`) and accepts only `Host` values for its bind address or the listed names.
- **Linking is interactive.** An unlinked bridge prints QR codes, waits three minutes and returns from `main`, which is exit status `0`. `events.LoggedOut` only logs a warning.
- **Times carry the host's zone.** Messages are stored as text with the local offset, and queries compare and sort that text. A container runs in UTC by default, which would sort new messages wrongly against old ones.
- **Audio conversion uses the temporary folder.** `send_audio_message` may write an `.ogg` there and pass its path to the bridge, so both must see that file at the same path.

## Goals / Non-Goals

**Goals:**
- Local Claude keeps every tool, and Muse keeps exactly the profile it has today.
- The Mac and Muse reach the host from any network, with nothing open on the LAN or the internet.
- The existing session and history move without linking again, and can move again later.

**Non-Goals:**
- Protecting the store from root on the host or from the Proxmox administrator.
- High availability. Only one bridge may ever run on a session.
- Testing the containers against WhatsApp before the migration: that would need a second linked device.
- Running the containers on the user's Mac, which is short of disk space. The Mac only gets the updated programs.

## Decisions

### 1. Containers in a VM, not a direct installation

An earlier draft installed both programs on Debian with systemd units. Containers replace it because the user wants to move the services between hosts: a new host needs only Podman, Tailscale and the data folders, not Go, a C compiler and uv.

- **Rejected, keeping both methods:** two deployments to document and test for one user.
- **Rejected, an LXC container on Proxmox:** it shares the hypervisor's kernel, and the store holds the session key.

### 2. AlmaLinux 10 as the host

It has Podman, Quadlet and SELinux built in. On 2026-12-13 its repositories carry Podman 6.1.4 and 7.1.5, newer than the 6.1.3 that fixes CVE-2026-94603, and the installation checks for at least 6.1.3.

- **Rocky Linux 10** is equivalent, with the same Podman versions. The image is a variable, so changing to it needs no other edit. AlmaLinux is the default because its cloud image was newer and its advisory for that CVE could be confirmed.
- **Rejected, Debian 13:** it ships Podman 5.4.2, still listed as affected by that CVE and others.

The container images do not depend on the host's distribution.

### 3. Two images from one `Containerfile`

- **`bridge`:** a Go build stage with CGO, and a slim Debian runtime with the binary, `tzdata` and certificates.
- **`mcp`:** Python on slim Debian with the locked dependencies installed by uv at build time, and FFmpeg. It starts Python directly, so it never resolves packages at run time.
- Both keep the repository's layout under `/app`, so the relative store paths work without code changes. Base images are pinned by digest.
- `.containerignore` lists what is allowed in, instead of what is left out, so a new private file is excluded by default.
- Images are built on the host that runs them. A registry is left out until a second host needs it.

### 4. One pod with a fixed internal address

Both containers share a pod, so the bridge stays on `127.0.0.1:8080` with no change and the host cannot reach it.

The pod has a fixed address on its own Podman network, and the MCP server binds to that address. Podman publishes port `8765` only on the Tailscale address. `WHATSAPP_MCP_ALLOWED_HOSTS` lists the Tailscale address and the MagicDNS name, because clients send those as `Host`. No change to `remote_http.py` is needed.

- **Rejected, host networking:** simpler, but the bridge's API would be open to every process on the host.
- **Rejected, allowing `0.0.0.0` in containers:** it weakens a safe default for everyone.

The host sets `net.ipv4.ip_nonlocal_bind=1`, so the pod can start before Tailscale has its address.

### 5. Folders and identity

| Host folder | In the containers | Access |
|---|---|---|
| `/srv/whatsapp-mcp/store` | `/app/whatsapp-bridge/store` | Bridge read and write, MCP read-only |
| `/srv/whatsapp-mcp/outbox` | Same path as on the host | Bridge read-only, local MCP sessions read and write |
| `/srv/whatsapp-mcp/env/*.env` | Environment only | Mode `600` |

- `/srv/whatsapp-mcp` is the VM's data disk.
- A locked host user `whatsapp` owns the folders and runs Podman rootless, with lingering on. `keep-id` maps it to the user inside, so files keep one owner.
- Units drop all capabilities, forbid new privileges, use a read-only root and set umask `0077`.
- Each container has its own env file. The bridge's allowlist and tokens are not given to a container that does not need them.
- `WHATSAPP_MEDIA_ROOTS` is the outbox, and local sessions use a folder inside it as `TMPDIR`, so converted audio is visible to the bridge. A timer removes files after seven days.

### 6. Unattended mode is opt-in

`WHATSAPP_REQUIRE_SESSION` is a separate setting instead of a check for a terminal. People who read the QR code from container logs would otherwise lose it. Status `78` (`EX_CONFIG`) is what the env wrapper already uses. The bridge's unit combines `Restart=always`, needed because some failed starts return `0`, with `RestartPreventExitStatus=78`.

This also protects the migration: a wrong or empty store stops the service instead of linking a second device. The decisions live in `unattended.go` as functions over injected values, so tests need no WhatsApp client. The missing time zone is checked by the container's entry point, because it is a problem only there.

### 7. Local Claude over SSH, in a temporary container

`claude mcp add whatsapp -- ssh whatsapp-mcp` reaches a forced command, `deploy/ssh/mcp-entry.sh`, which reads `SSH_ORIGINAL_COMMAND`:

| Client command | Effect |
|---|---|
| (none) | Start an MCP container over stdio in the pod, removed at the end |
| `get <path>` | Write a media file to standard output |
| `put <name>` | Read standard input into the outbox and print the path |

- The temporary container shares the pod's loopback, so the bridge gives it full access, as today. It does not receive the remote token.
- Everything after the first space is one literal argument. The script uses no `eval` and starts no shell with client text.
- `get` translates the container path that `download_media` returns, resolves the real path and requires `store/<chat>/<file>`, which excludes the databases at the top of `store/`.
- `put` writes to a temporary name with a size limit, then links it into place without overwriting.
- The key's line starts with `restrict`, so it gives no terminal, forwarding or agent. Administration uses another user.

**Rejected:** a full-access HTTP profile (a second network token able to send to anyone), Podman's remote socket (control of every container), and SFTP on `store/` (it exposes the session database).

### 8. Terraform creates the VM, a script sets up the host

`deploy/terraform/proxmox/` uses the `bpg/proxmox` provider, pinned in the lock file, and only features that OpenTofu also has.

- **Contents:** one VM from the cloud image (2 vCPU, 4 GB of RAM, a 20 GB system disk and a 20 GB data disk) with `prevent_destroy`. The memory covers building the images on the VM.
- **Only Proxmox's own cloud-init fields** (user, key, address). Custom snippets would need SSH access to the hypervisor.
- **`deploy/podman/setup-host.sh`** does the rest inside the VM and can be run again safely: packages, data disk, user, time zone, firewall and folders.
- **`tailscale up` is run by hand.** A key in Terraform would stay in its state.
- **Real values and state** stay out of this public repository.

### 9. A Proxmox token that can only manage this VM

`deploy/terraform/proxmox/create-api-access.sh` is run once by the administrator on the Proxmox node. It creates a pool, a user without a password, an API token with an expiry date, and roles granted only where they are needed:

| Where | What it allows |
|---|---|
| The pool | Create, configure, start and stop its VMs |
| The chosen storage | Use space and see its contents |
| The chosen network bridge | Connect a VM to it |

- **The same script downloads the cloud image** and checks its SHA-256. Through the API, that download needs `Sys.Modify`, a privilege over the node that the token should not have.
- **The token is shown once, in the administrator's terminal.** They save it in a local file with mode `600`, from which Terraform reads `PROXMOX_VE_API_TOKEN`. It is not pasted into a chat or a repository file.
- **The exact privileges depend on the Proxmox version** (9 changed the list), so the script checks the version and the first plan confirms them.
- **Rejected, the provider's example role:** it is granted over the whole server, and its own documentation calls it too permissive for most uses.

### 10. Tailscale for every client

The VM joins the user's tailnet as its own device.

- **Access rules.** A tailnet allows every device to reach every other by default. The guide gives a policy example: the Mac reaches ports `22` and `8765`, Muse only `8765`.
- **Firewall.** Incoming traffic is accepted only on `tailscale0`, after Tailscale works. The Proxmox console is the way back in.
- **Key expiry** is disabled for the VM, or it would drop off the tailnet.

## Risks / Trade-offs

- **[Two bridges on one session]** → They disconnect each other. The guide stops the Mac's bridge before copying and does not start it again.
- **[Going back with an old copy]** → The session's encryption state moves forward on the host, so the Mac's original store becomes stale. Going back means stopping the host and copying its store to the Mac.
- **[Root, the hypervisor or a backup reads the store]** → Not preventable here. The guide asks for a personal hypervisor, encrypted storage and encrypted backups.
- **[The SSH key is stolen]** → It gives the same access as local Claude: reading everything and sending to anyone. It gives no shell, can be removed on the host, and works only from devices the tailnet allows.
- **[Muse reads every chat]** → Unchanged from today. The per-chat read allowlist stays in `TODO.md`.
- **[Local webhooks stop reaching the host]** → `localhost` in a listener now means the pod. The guide lists the listeners to review before moving.
- **[Media takes an extra step]** → Claude must use `get` and `put` around `download_media` and `send_file`. The guide shows both commands.
- **[SQLite locks across containers]** → They work on one local file system, never on a network share. The container check reads while the store is being written.
- **[whatsmeow or a base image becomes outdated]** → Nobody sees a terminal. The guide covers rebuilding, keeping the previous image to go back, and reading the log.
- **[The provider is at version 0.x]** → Its version is locked and changed on purpose.

## Migration Plan

1. Update the dependencies (done before this change) and restart the Mac's services on them.
2. Create the Proxmox access, then the VM with Terraform.
3. Set up the host, join the tailnet and apply the access rules.
4. Build the images on the VM and check them with a made-up store. Start the units with an empty store and confirm the bridge stops with status `78`.
5. With the user's go-ahead, stop both processes on the Mac, copy `store/` over SSH with the administration user, compare checksums, and set owner and modes.
6. Start the units. Check the `Using store:` line, that no QR code is asked for, and that new messages arrive.
7. Set a new remote token, and update the address and token in Muse. Replace the `whatsapp` MCP entry on the Mac with the SSH one.
8. Keep the Mac's old `store/` untouched until the user decides what to do with it.

**Rollback:** stop the units, copy the host's `store/` back to the Mac, and start the bridge there.
