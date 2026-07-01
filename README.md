# keiji

keiji is a causal flight recorder for OCI containers.

The long-term goal is to wrap an OCI runtime such as `runc`, record what happened during a container execution, and produce replayable capsules plus human-readable failure explanations.

`keiji` means detective. The project starts small: first we learn how OCI bundles and `runc` work, then we build a wrapper around that flow.

## Current Status

Phase 0 is complete:

- Created a tiny OCI bundle manually.
- Generated `config.json` with `runc spec`.
- Ran the bundle directly with `sudo runc run`.
- Verified stdout and exit code from a non-interactive container run.

Phase 1 is in progress:

- Minimal Go CLI skeleton.
- `keiji version` command.

## Usage

Run from source:

```bash
go run . version