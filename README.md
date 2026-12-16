# Lima VM Live Suspend & Resume (PoC Status Log)[^1]

## Feature Overview
Live VM suspend and resume for Lima (`limactl suspend` / `limactl resume`), tracked under upstream Issue #598:
- **Save-to-disk + exit model:** `limactl suspend` asks `HostAgent` (over `ha.sock`) to tear down SSH/port-forwards/mounts, pause the VM, persist CPU + RAM + device state to disk (`StatusSuspended`), and exit `HostAgent` and the hypervisor cleanly.
- **Resume:** `limactl resume` restores the VM from its saved state without a cold boot, skips `cidata.iso` regeneration, pins/warns on `lima.yaml` drift, replays active `GuestAgent` port forwards, and runs immediate clock sync.
- **Drivers & Contract:** Implemented for **`vz`** (`darwin/arm64`, macOS 14+ via `Virtualization.framework`), **`qemu`** (QMP `savevm` / `quit` / `-loadvm` when no `9p`/`virtiofs` mounts are active), and projected over **`pkg/driver/external`** gRPC (`driver.proto`).

---

## Test Results

### Unit Tests (`go test`)
- **Passed** across all modified packages (`pkg/driver/vz`, `pkg/driver/qemu`, `pkg/driver/external/server`, `pkg/hostagent`, `pkg/hostagent/api/client`, `pkg/instance`, `pkg/store`, `pkg/limatype`, `cmd/limactl`).
- Covers `StatusSuspended` inspection, `HostAgentClient.Suspend` HTTP status handling, external driver gRPC `Suspend` (`Unimplemented` and success paths), `Instance.Suspend` status guards, and `lima.yaml` pinning/drift fallback.

### Live End-to-End Tests (`darwin/arm64`)

| Driver | Guest OS / Kernel | Mount Type | Outcome | Notes |
| --- | --- | --- | --- | --- |
| `vz` | Alpine 3.24 | none | 🟢 **Pass** | Suspend ~1s, resume ~1s; `boot_id`, `/tmp` RAM file, background `nc` process, and `TimeSync` (`-18.5s` drift -> `0ms`) verified. |
| `vz` | Ubuntu 26.04 (`ubuntu-lts`) | `virtiofs` | 🟢 **Pass** | Suspend ~2s, resume ~2s; `boot_id`, `/tmp` RAM file, `ssh.overVsock`, `systemd`, `containerd`, `TimeSync`, and dynamic `portForwards` (`HTTP 200` on `127.0.0.1:18080`) verified. |
| `vz` | Debian 13 (`genericcloud`, `-cloud-arm64`) | `virtiofs` / `reverse-sshfs` / none | 🔴 **Fail** | `RestoreMachineStateFromURL` fails with `VZErrorDomain Code=12 ("invalid argument")`. |
| `vz` | Debian 12 (`genericcloud`, `-cloud-arm64`) | `virtiofs` | 🔴 **Fail** | Same `VZErrorDomain Code=12 ("invalid argument")` on restore. |
| `vz` | Debian 13 (`linux-image-arm64`, `6.12.121+deb13-arm64`) | `virtiofs` | 🟢 **Pass** | Swapping off `-cloud-arm64` to full `linux-image-arm64` kernel resolved `Code=12`; suspend/resume ~2s with `virtiofs` and `ssh.overVsock`. |
| `qemu` | Alpine 3.24 | `9p` (default) | 🔴 **Fail (expected)** | QEMU blocks `savevm` when `9p` or `virtiofs` is mounted; `CanSuspend` now gates QEMU to `reverse-sshfs` or no mounts. |
| `qemu` | Alpine 3.24 | `reverse-sshfs` | 🟢 **Pass** | Suspend ~1s, resume ~1s; `boot_id`, `/tmp` RAM file, and `reverse-sshfs` unmount/remount verified. |
| `qemu` | Debian 13 (`genericcloud`, `6.12.118+deb13-cloud-arm64`) | none | 🟢 **Pass** | Suspend ~1s, resume ~1s; `boot_id` and `/tmp` RAM file verified. |

---

## Open Items Before Upstream PRs
1. Slice `vm_pause_restore_poc` into small, standalone PRs off `upstream/master` (without this `README.md`).
2. Decide whether to investigate Debian `-cloud-arm64` `VZErrorDomain Code=12` further or document it as a known guest-kernel limitation on `vz`.

[^1]: This `README.md` is a PoC status log on the fork branch (`vm_pause_restore_poc`) and **must not be included in upstream PRs** to `lima-vm/lima`.
