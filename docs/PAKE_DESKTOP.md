# Pake desktop shell for agent-token-monitor (Windows)

Pake wraps **http://127.0.0.1:8092/charting.html** in a Tauri WebView2 window. The **Go backend** (`agent-token-monitor.exe`) must be running on port 8092.

## Prerequisites

- Node ≥18, global `pake-cli` (`pnpm install -g pake-cli`)
- Rust ≥1.85 (Pake prompts if missing)
- Visual Studio Build Tools (Windows, for Tauri)

Your fork: **https://github.com/arwei944/Pake** (clone at `~/Pake` optional for CLI dev).

## One-shot build (installer + standalone exe)

```powershell
cd C:\Users\Administrator\low-entropy-core\examples\agent-token-monitor
# Ensure API is up (first collect may take ~20s)
.\restart-monitor.ps1
Start-Sleep -Seconds 15
.\build-pake-desktop.ps1
```

Output (current directory):

- `Agent Token Monitor.exe` — standalone (with `--keep-binary`)
- `Agent Token Monitor_x64.msi` — installer (unless `--IterativeBuild`)

## Daily use

```powershell
.\launch-pake-desktop.ps1
```

Starts hidden `agent-token-monitor.exe` if needed, then opens the Pake app.

## Manual CLI

```powershell
pake http://127.0.0.1:8092/charting.html `
  --name "Agent Token Monitor" `
  --width 1400 --height 900 `
  --app-version 5.9.4 `
  --keep-binary `
  --iterative-build
```

Remove `--iterative-build` for MSI + full bundle (slower).

## Troubleshooting (Windows)

### `link: extra operand` / GNU `link` from Git

Git for Windows puts `usr\bin\link.exe` (GNU **coreutils**, not MSVC) early on `PATH`. Rust/Tauri then call the wrong linker.

`build-pake-desktop.ps1` already:

1. Strips `Git\usr\bin` from `PATH`
2. Sets `CARGO_TARGET_X86_64_PC_WINDOWS_MSVC_LINKER` to rust’s `lld-link.exe` when present

If build still fails, install **Visual Studio 2022 Build Tools** → workload **Desktop development with C++**, then re-run.

### No Pake exe yet

```powershell
.\launch-edge-app.ps1   # Edge/Chrome --app= window (needs :8092 backend)
```