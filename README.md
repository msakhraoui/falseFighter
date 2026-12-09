<div align="center">
 
# falseFighter
 
### File integrity monitoring (FIM) for Linux, written in Go. Work in progress.
 
**Hash your files. Watch them. Get alerted when something changes.**
 
[![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat-square&logo=go&logoColor=white)](https://go.dev/)
[![Status](https://img.shields.io/badge/status-work_in_progress-f4c430?style=flat-square)](#current-status)
[![Platform](https://img.shields.io/badge/platform-Linux-informational?style=flat-square)](#limitations)
 
**[Quick start](#quick-start) · [How it works](#how-it-works) · [Current status](#current-status) · [Repository layout](#repository-layout)**
 
</div>
 
> [!IMPORTANT]
> This is not production software. Use it on machines you own.
 
---
 
## What it does
 
falseFighter takes a snapshot of important files (like `/etc/passwd` and `/etc/shadow`), then tells you when any of them is created, modified, or has its permissions changed.
 
It uses only native Go for the core work: no shelling out to `sha256sum` or `find`.
 
## Quick start
 
> [!NOTE]
> `hids init` and `hids scan` work. `watch` and `rebaseline` are the target for v0.1 and are not built yet. See [Current status](#current-status).
 
### Prerequisites
 
- Linux
- Go 1.22 or later
- Root access (needed to read files like `/etc/shadow`)
 
### Build and run
 
```bash
git clone https://github.com/msakhraoui/falseFighter && cd falseFighter
go build -o hids ./cmd/hids
 
sudo ./hids init /etc/ssh /etc/hostname   # build the baseline from these paths
sudo ./hids scan /etc/ssh /etc/hostname   # compare the current state to the baseline
 
sudo ./hids watch       # planned: monitor in real time
sudo ./hids rebaseline  # planned: accept the current state as trusted
```
 
Both commands take one or more files or directories. Directories are scanned recursively. `init` writes `baseline.json` in the current directory, and `scan` reads it from there.
 
### Example
 
```bash
mkdir /tmp/lab && echo a > /tmp/lab/a.txt && echo b > /tmp/lab/b.txt
./hids init /tmp/lab
 
echo changed >> /tmp/lab/a.txt
echo c > /tmp/lab/c.txt
chmod 600 /tmp/lab/b.txt
 
./hids scan /tmp/lab
# modified /tmp/lab/a.txt
# metadata /tmp/lab/b.txt
# created /tmp/lab/c.txt
```
 
A scan with no differences prints nothing.
 
## How it works
 
Three phases: **baseline, monitor, respond**.
 
```
 1. BASELINE            2. MONITOR                   3. RESPOND
 hids init              hids scan / hids watch       alert
 ┌──────────────┐       ┌──────────────────────┐     ┌────────────────┐
 │ walk paths   │       │ walk or fsnotify     │     │ JSON log line  │
 │ hash + stat  │──────▶│  → snapshot the file │────▶│ (path, old and │
 │ save to JSON │       │  → diff vs baseline  │     │  new hash)     │
 └──────────────┘       └──────────────────────┘     └────────────────┘
        │                         ▲
        ▼                         │
   baseline.json ─────────────────┘
```
 
- **Baseline:** for each file, store SHA-256, mode, uid, gid, size, mtime, inode.
- **Monitor:** `scan` compares on demand. `watch` (planned) will use fsnotify for real-time events, plus a periodic full scan as a safety net for missed events.
- **Respond:** today, changes print to the terminal. A JSON alert log is planned. The baseline is never updated automatically, only by `hids rebaseline` (planned).
 
### What counts as a change
 
| Before | Now | Result |
| :--- | :--- | :--- |
| not in baseline | exists | created |
| in baseline | missing | deleted (not reported by `scan` yet) |
| in baseline | different hash | modified |
| in baseline | same hash, different mode/uid/gid | metadata changed |
 
## Current status
 
### Implemented
 
- `record`: the per-file metadata struct
- `scanner`: `Snapshot()` hashes and stats one file, `Walk()` scans a directory tree and skips unreadable files with a warning
- `baseline`: `New()`, `Set()`, `Get()`, `Save()`, and `Load()` keep records in memory and read/write them as JSON, with an atomic write
- `differ`: `Diff()` compares a baseline record with the current one (created, deleted, modified, metadata)
- `hids init <path>...`: scans the given paths and writes `baseline.json`
- `hids scan <path>...`: scans the given paths and prints every created, modified, or metadata-changed file
 
### Planned
 
- Deleted-file detection in `scan` (files in the baseline that are gone from disk)
- `hids rebaseline`
- `watcher`: real-time monitoring with fsnotify
- `alert`: JSON alert log
- `parser`: field-level diff for `/etc/passwd` and `/etc/shadow` (new user, UID changed to 0, shell changed)
- Config file (watched paths, excludes)
- systemd service
 
## Repository layout
 
```
falseFighter/
├── cmd/hids/          # CLI: main.go (command dispatch), init.go, scan.go
├── internal/
│   ├── record/        # shared Record struct
│   ├── scanner/       # Snapshot() and Walk()
│   ├── baseline/      # in-memory baseline, save/load JSON
│   ├── differ/        # Diff()
│   ├── watcher/       # planned
│   ├── parser/        # planned
│   ├── alert/         # planned
│   └── config/        # planned
├── go.mod
├── LICENSE
└── README.md
```
 
## Limitations
 
- Linux only (uses `syscall.Stat_t` and inotify).
- Run as root to see root-only files. As a normal user, unreadable files are skipped and logged.
- `scan` does not report deleted files yet.
- `scan` only checks the paths you pass it, and does not remember what `init` covered. Pass the same paths to both.
- Symlinks, sockets, and devices are skipped. Only regular files are recorded.
- `hids init` replaces any existing `baseline.json`. Pass every path you want tracked in one command.
- Output is plain text for now.
- fsnotify is not recursive, so new subdirectories will need to be added at runtime once `watch` exists.
- The baseline file can be tampered with by anyone who gets root. Protecting it is on the roadmap.
 
## Contributing
 
Feedback is welcome. [Open an issue](https://github.com/msakhraoui/falseFighter/issues) to report a bug or suggest a feature.
 
## License
 
[GPL-3.0](LICENSE)
 

