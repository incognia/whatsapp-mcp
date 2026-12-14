# Spec Delta

## Purpose

Creates the dedicated virtual machine for the bridge declaratively, so it can be rebuilt on another hypervisor node without exposing credentials or destroying the message history by accident.

## ADDED Requirements

### Requirement: Declarative VM
The repository SHALL provide a Terraform configuration, also usable with OpenTofu, that creates one VM on Proxmox from a cloud image verified by checksum. Node, storage, network, size, administrator and SSH key SHALL be variables.

#### Scenario: First creation
- **WHEN** the user applies the configuration with their values
- **THEN** a VM exists that the administrator can enter with the given SSH key and no password

#### Scenario: No changes
- **WHEN** the configuration is planned again with the same values
- **THEN** the plan reports no changes

### Requirement: No secrets or real values in the repository
The configuration SHALL take the Proxmox credential from the environment and SHALL NOT handle WhatsApp tokens or Tailscale keys. The repository SHALL hold only example values, and real values and state files SHALL be ignored by Git.

#### Scenario: State file inspected
- **WHEN** the state file of an applied configuration is read
- **THEN** it contains no Proxmox token, Tailscale key or WhatsApp token

### Requirement: History protected from accidental destruction
The message history SHALL live on a disk apart from the operating system's, and a plan that would destroy the VM SHALL fail until the user removes that protection on purpose.

#### Scenario: Change that forces a replacement
- **WHEN** a changed value would replace the VM
- **THEN** the plan fails with an error and nothing is destroyed

### Requirement: Limited Proxmox credential
The repository SHALL provide a way to create the Proxmox credential for the configuration. That credential SHALL be able to manage only the VMs of its own pool, on the chosen storage and network, SHALL have an expiry date, and SHALL NOT be written to a file by the program that creates it.

#### Scenario: Other VM on the same hypervisor
- **WHEN** the credential is used to change or delete a VM outside its pool
- **THEN** Proxmox refuses the request

#### Scenario: Node settings
- **WHEN** the credential is used to change the hypervisor's own configuration
- **THEN** Proxmox refuses the request
