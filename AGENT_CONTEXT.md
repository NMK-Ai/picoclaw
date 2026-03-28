# PicoClaw — agent session log

## 2026-03-28 — Read-only `$HOME` (comma / embedded Linux)

- **Task intent:** Compare cloned repo with deployment on `kommu@192.168.100.92`; fix defaults when `$HOME` is read-only.
- **Remote findings:** Device is Android (comma-style). `/system` is **ro**; `$HOME` → `/data/data/com.termux/files/home` → symlink → `/system/comma/home` (**not writable**). Binaries present: `/data/picoclaw`, `/data/picoclaw-launcher`, `/data/picoclaw-launcher-tui`. No `~/.picoclaw` on device until a writable home is used.
- **Code changes:** Added `pkg.DefaultPicoclawHomeDir()` with writable `$HOME` check and fallback to `filepath.Join(os.TempDir(), "picoclaw-home")`; routed prior `UserHomeDir()+/.picoclaw` call sites through it (CLI, web backend, auth, agent skills dir, migrate, weixin/wecom stores, launcher-tui). Extended `credential.allowedSSHKeyPath` to allow keys under that resolved default home. Documented behavior in `docs/configuration.md`.
- **Files touched:** `pkg/picoclaw_home*.go`, `pkg/picoclaw_home_test.go`, `pkg/credential/credential.go`, `pkg/config/{defaults.go,config.go}`, `cmd/picoclaw/internal/helpers.go`, `web/backend/utils/runtime.go`, `web/backend/api/{skills.go,session.go}`, `pkg/auth/store.go`, `pkg/agent/context.go`, `pkg/migrate/internal/common.go`, `pkg/channels/weixin/state.go`, `pkg/channels/wecom/reqid_store.go`, `cmd/picoclaw-launcher-tui/config/config.go`, `cmd/picoclaw-launcher-tui/ui/{channels.go,gateway.go}`, `pkg/config/config_test.go`, `docs/configuration.md`, this file.
- **Validation:** `go test` not run (Go toolchain not available in agent environment). Run: `cd /home/ting/workspace/picoclaw && go test ./...`
- **Risks / follow-ups:** For strictly persistent storage on some hosts, set `PICOCLAW_HOME` (e.g. `/data/picoclaw-data` on the device). Rebuild ARM64 binaries and redeploy to `/data/` to pick up the fix.

## Next agent

- Run full `go test ./...` after installing Go 1.25+; cross-build `GOOS=linux GOARCH=arm64` and sync binaries to the device if desired.
