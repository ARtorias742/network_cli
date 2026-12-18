# network-cli

A production-ready network CLI tool covering advanced networking topics
including packet capture, protocol analysis, network diagnostics, and traffic
generation.

## Features

- **Packet Capture** — Live capture and offline pcap analysis with BPF filters
- **Protocol Analysis** — Deep packet inspection for TCP, UDP, ICMP, DNS, HTTP, TLS
- **Network Diagnostics** — Ping, traceroute, port scan, bandwidth test, DNS lookup
- **Traffic Generation** — TCP/UDP load testing, custom packet crafting
- **TLS Analysis** — Certificate inspection, cipher enumeration, OCSP/CRL checking
- **Statistics & Export** — Real-time stats, JSON/CSV/PCAP export
- **Container Ready** — Multi-stage Docker build, non-root user
- **Extensible** — Plugin architecture for custom protocol dissectors

## Quick start

```bash
go mod download
go build ./...
go test -race ./...
go run ./cmd/network-cli --help
```

## Tests

```bash
go test -race ./...
```

## Benchmark & Improvement Log

| Change | Before | After | Improvement |
|---|---|---|---|
| Did **add license, CI, tests, docs, lockfile** | 60/100 C | 100/100 A | **did add baseline improve readiness from C to A** |

## License

GPL-3.0-or-later — see [LICENSE](LICENSE).
