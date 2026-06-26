# offsec-fw

A modular offensive security automation framework, written in Go. It chains
reconnaissance, vulnerability scanning, and reporting into a single
pipeline — the offensive counterpart to a defensive SIEM/SOC platform.

> ⚠️ **For authorized testing only.** Use this against your own lab
> environments, intentionally vulnerable VMs (Metasploitable2, DVWA), or
> targets you have explicit written permission to test (e.g. HackTheBox,
> TryHackMe). Do not scan systems you don't own or have authorization for.

## Status: v0.1 — Recon module

This is the first milestone of a planned multi-stage pipeline:

- [x] **v0.1 — Recon module** (this release): wraps nmap, parses results into
      structured JSON
- [ ] v0.2 — Vulnerability scan module (Nuclei integration, CVE cross-referencing)
- [ ] v0.3 — Report engine (HTML report generation)
- [ ] v0.4 — Exploit module (safe, non-destructive checks only — default
      creds, known info leaks)
- [ ] v0.5 — Scan profiles, concurrency tuning, polish

## Requirements

- [Go](https://go.dev/dl/) 1.22+
- [nmap](https://nmap.org/download.html) installed and on your `PATH`

## Build

```bash
go build -o offsec-fw .
```

This produces a single binary — `offsec-fw` (or `offsec-fw.exe` on Windows).

## Usage

```bash
# Basic scan
./offsec-fw scan --target 192.168.1.10

# Specific port range
./offsec-fw scan --target 192.168.1.10 --ports 1-1000

# Fast scan (fewer ports, quicker)
./offsec-fw scan --target scanme.nmap.org --fast

# Custom output path
./offsec-fw scan --target 192.168.1.10 --output results/scan1.json
```

### Example output

```
[*] Scanning 192.168.1.10 ...
[+] Scan complete in 6.3s — 1 host(s) found
    Host: 192.168.1.10 (up) — 1 open port(s)
      8888/tcp  open     http 0.6
[+] Results saved to scan.json
```

Results are saved as structured JSON, ready to be consumed by the upcoming
vulnerability scan and report modules:

```json
{
  "target": "192.168.1.10",
  "started_at": "2026-06-26T00:01:27Z",
  "duration": "6.3s",
  "hosts": [
    {
      "ip": "192.168.1.10",
      "state": "up",
      "ports": [
        {
          "number": 8888,
          "protocol": "tcp",
          "state": "open",
          "service": "http",
          "product": "SimpleHTTPServer",
          "version": "0.6"
        }
      ]
    }
  ]
}
```

## Project structure

```
offsec-fw/
├── main.go                  # entry point
├── cmd/
│   ├── root.go               # cobra root command
│   └── scan.go                # `scan` subcommand
├── internal/
│   ├── models/types.go        # shared data structures
│   ├── recon/nmap.go           # nmap wrapper + XML parsing
│   └── storage/store.go         # JSON result persistence
└── go.mod
```

## Why Go?

Real-world offensive/security tooling (Nuclei, Trivy, Subfinder, httpx) is
predominantly written in Go — native concurrency makes scanning fast, and
`go build` produces a single dependency-free binary that's trivial to
distribute, unlike a Python script needing a venv and requirements.txt.

## Roadmap / contributing

This is an active solo project built as part of a cybersecurity portfolio.
Planned next steps are tracked above. Issues and PRs welcome if you find
this useful.

## License

MIT
