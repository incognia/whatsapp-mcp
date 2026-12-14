# Tasks

## 1. Unattended mode (`bridge-unattended-mode`)

- [ ] 1.1 Add `whatsapp-bridge/unattended.go` with the `WHATSAPP_REQUIRE_SESSION` setting, the exit status `78` and the decision for a missing session, and call it in `main.go` before linking. Verify with table tests for the setting's values and for a linked and an unlinked store in both modes.
- [ ] 1.2 Stop the bridge on `events.LoggedOut` in unattended mode through the normal shutdown path, then exit with `78`. Verify with a test that a logout requests the stop in unattended mode only, and that a disconnect never does.
- [ ] 1.3 Document the variable in the README Configuration table and the status in Troubleshooting. Verify by running the built bridge from a temporary folder with an empty store: it exits with `78`, prints no QR code, and `go vet ./...` and `go test -race ./...` pass.

## 2. Proxmox access and VM (`host-provisioning`)

- [ ] 2.1 Add `deploy/terraform/proxmox/create-api-access.sh`: pool, roles, user, token with expiry, and the cloud image with its checksum. Verify with `shellcheck`, that its dry run prints every command and changes nothing, and that a second run changes nothing.
- [ ] 2.2 Add the Terraform configuration with its variables, outputs, lock file and `terraform.tfvars.example`, and ignore real values and state in `.gitignore`. Verify with `terraform fmt -check`, `terraform validate`, and `git check-ignore` on a sample state and values file.
- [ ] 2.3 With the node, storage and network given by the user, show the exact commands of 2.1 and have the user run them on the node. Verify that the token can read its pool, and that changing a VM outside it and changing node settings are refused by its effective permissions, without trying it on a real VM.
- [ ] 2.4 Show the Terraform plan and apply it only after the user's approval. Verify that SSH works with the key, and that a second plan reports no changes.
- [ ] 2.5 Add `deploy/podman/setup-host.sh` and run it on the VM, with `tailscale up` run by the user. Verify with `shellcheck`, that a second run changes nothing, and that Podman is 6.1.3 or later.

## 3. Images and units, checked on the VM (`container-deployment`)

- [ ] 3.1 Add the allow-list `.containerignore` and `deploy/podman/Containerfile` with the `bridge` and `mcp` targets. Verify that both build with Podman on the VM, and that a build in a temporary clone with a made-up `store/` and env file leaves neither in any layer.
- [ ] 3.2 Add the container entry point check for the time zone. Verify that the bridge container exits with the named error without `TZ`, and with `78` with `TZ` and an empty store.
- [ ] 3.3 Add the Quadlet units (network, pod, bridge, remote MCP), the outbox clean-up timer and the env examples, with fictitious values only. Verify with Quadlet's dry run on the VM that every unit is generated without warnings.
- [ ] 3.4 Add `deploy/podman/check.sh`, which starts the pod with a made-up store and no WhatsApp connection. Verify that it passes: `401` without token, `403` with a foreign `Host`, chats listed with the token, the REST port closed from outside the pod, writes to the store refused in the MCP container, and reads working during writes from another container.

## 4. SSH access (`ssh-mcp-access`)

- [ ] 4.1 Add `deploy/ssh/mcp-entry.sh` with the MCP start and the refusal of unknown commands. Verify with pytest, in a temporary folder layout with a stand-in for Podman, that an empty command starts the stdio container without the remote token, that others are refused, and that `$(…)`, `;` and newlines are never executed; and with `shellcheck`.
- [ ] 4.2 Add `get`. Verify with pytest: exact bytes for a file in a chat folder, by its container path; refusal of the databases, `..`, paths elsewhere, symbolic links that leave the folder, and folders.
- [ ] 4.3 Add `put`. Verify with pytest: the printed path and bytes; refusal of names with `/`, hidden or empty names, an existing name and a file over the limit, with no partial file left.

## 5. Guide and installation on the VM

- [ ] 5.1 Write `docs/dedicated-host.md`: the Proxmox access, Terraform, host set-up, Tailscale (joining, access rules, key expiry, firewall), units, SSH key and client set-up, migration, listeners to review, media transfer, updates, encrypted backups, re-linking, moving to another host and rollback. Verify that every command is run as written in groups 2 and 5, and correct the guide where it differs.
- [ ] 5.2 Link the guide from the README, update `AGENTS.md` (deployment table, and where the live bridge may run), and close #53 and the systemd part of #88 in `TODO.md`. Verify that the links resolve and that no real address, number or name appears in the diff.
- [ ] 5.3 Start the units without the real store. Verify that the bridge's unit stops with `78` and is not restarted, and that ports `8080` and `8765` do not answer from the LAN.
- [ ] 5.4 With the user's explicit go-ahead to copy `store/`, migrate the session. Verify matching checksums, no QR code, the expected `Using store:` line, and a new message arriving with the right time and order.
- [ ] 5.5 Connect the Mac over SSH and Muse over HTTP. Verify that the Mac lists every stdio tool, fetches a downloaded image and uploads a file without sending it; that Muse lists chats and cannot reach port `22`; and that a remote send to a recipient outside the list gets `403`.
- [ ] 5.6 Reboot the VM. Verify that both services return without a login, and record the results of 5.3 to 5.6 in `live-check.md` with no personal data.

## 6. Final checks

- [ ] 6.1 Run `go vet ./...`, `go test -race ./...`, `uv run pytest` and `openspec validate linux-dedicated-host --strict`, and add the CHANGELOG bullets to the current Mexico City date block. Verify that all pass and that the CHANGELOG diff only inserts lines.

## Workflow follow-up

- Archive the change with `/opsx:archive` once the user has reviewed it.
- Commit through `/changelogger` and `/commit` only when the user asks.
