# network-cli

A production-ready network CLI tool covering advanced networking topics including packet capture, protocol analysis, network diagnostics, and traffic generation.

## Features

- 📡 **Packet Capture** — Live capture and offline pcap analysis with BPF filters
- 🔍 **Protocol Analysis** — Deep packet inspection for TCP, UDP, ICMP, DNS, HTTP, TLS
- 📊 **Network Diagnostics** — Ping, traceroute, port scan, bandwidth test, DNS lookup
- 🚀 **Traffic Generation** — TCP/UDP load testing, custom packet crafting
- 🔒 **TLS Analysis** — Certificate inspection, cipher enumeration, OCSP/CRL checking
- 📈 **Statistics & Export** — Real-time stats, JSON/CSV/PCAP export
- 🐳 **Container Ready** — Multi-stage Docker build, non-root, CAP_NET_RAW
- 🔧 **Extensible** — Plugin architecture for custom protocol dissectors

## Quick Start

### Installation

```bash
# From source (requires Go 1.22+)
go install github.com/ARtorias742/network-cli/cmd/network-cli@latest

# Or build locally
git clone https://github.com/ARtorias742/network_cli.git
cd network_cli
make build
./bin/network-cli --help
```

### Docker

```bash
# Build image
docker build -t network-cli .

# Run with NET_RAW capability (required for packet capture)
docker run --rm --cap-add=NET_RAW --net=host network-cli capture -i eth0

# Or use docker-compose
docker compose up network-cli
```

## Usage Examples

### Packet Capture

```bash
# Capture on interface with BPF filter
network-cli capture -i eth0 -f "tcp port 80" -c 100 -o capture.pcap

# Live capture with statistics
network-cli capture -i eth0 --stats-interval 5s

# Analyze existing pcap
network-cli analyze capture.pcap --protocol tcp --stats
```

### Protocol Analysis

```bash
# HTTP analysis
network-cli analyze capture.pcap --protocol http --follow-stream

# TLS certificate inspection
network-cli tls inspect capture.pcap --verify-chain

# DNS analysis
network-cli analyze capture.pcap --protocol dns --show-queries
```

### Network Diagnostics

```bash
# Ping with custom options
network-cli ping google.com -c 10 -i 0.5 -s 1472

# Traceroute
network-cli traceroute google.com --max-hops 30 --timeout 2s

# Port scan
network-cli portscan 192.168.1.0/24 -p 80,443,22,3306 --rate 1000

# Bandwidth test (requires server mode on target)
network-cli iperf3 -c server.example.com -t 30 -P 4
```

### Traffic Generation

```bash
# TCP load test
network-cli generate tcp -t target.example.com:80 -r 10000 -d 60s

# UDP flood test
network-cli generate udp -t target.example.com:53 -r 50000 --payload-size 512

# Custom packet crafting
network-cli craft --eth-src aa:bb:cc:dd:ee:ff --ip-src 10.0.0.1 --tcp-dst 80 --flags SYN
```

## Configuration

Configuration file: `~/.config/network-cli/config.yaml`

```yaml
# Default interface
interface: eth0

# Capture settings
snaplen: 65535
promiscuous: true
buffer_size: 1048576

# Output
default_format: json
timestamp_format: rfc3339

# Diagnostics
ping_timeout: 2s
traceroute_max_hops: 30
portscan_rate: 1000

# Traffic generation
default_rate: 1000
default_duration: 30s
```

## Advanced Features

### BPF Filters

Standard Berkeley Packet Filter syntax:
```
tcp port 443
udp and dst port 53
icmp and not host 10.0.0.1
tcp[tcpflags] & tcp-syn != 0
```

### Plugin Development

Create custom protocol dissectors:

```go
package myplugin

import "github.com/ARtorias742/network-cli/pkg/dissector"

func init() {
    dissector.Register("myproto", dissector.Protocol{
        Name:        "MyProtocol",
        Port:        12345,
        DissectFunc: dissectMyProto,
    })
}
```

### Export Formats

- **JSON** — Structured output for automation
- **CSV** — Tabular data for spreadsheets
- **PCAP** — Standard packet capture format
- **Table** — Human-readable terminal output

## Architecture

```
network-cli/
├── cmd/
│   └── network-cli/         # Main CLI entry point
├── internal/
│   ├── capture/             # Packet capture (libpcap/gopacket)
│   ├── dissect/             # Protocol dissectors
│   ├── diag/                # Network diagnostics
│   ├── generate/            # Traffic generation
│   └── output/              # Formatters (JSON, CSV, PCAP, Table)
├── pkg/
│   ├── config/              # Configuration management
│   ├── dissector/           # Plugin interface
│   └── utils/               # Shared utilities
└── tests/
    ├── unit/                # Unit tests
    └── integration/         # Integration tests (require NET_RAW)
```

## Requirements

- **Go 1.22+** for building
- **libpcap-dev** (Linux) / **WinPcap/Npcap** (Windows) for packet capture
- **CAP_NET_RAW** capability or root for live capture
- **Docker** for containerized deployment

## Security

- Runs as non-root user in containers
- Requires explicit `CAP_NET_RAW` for packet capture
- No privileged containers
- Input validation on all user-supplied data
- Regular dependency scanning (govulncheck)

## Testing

```bash
# Unit tests
go test ./...

# With race detector
go test -race ./...

# Integration tests (require NET_RAW)
sudo -E go test -tags=integration ./tests/integration/...

# Coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

GPL-3.0-or-later — see [LICENSE](LICENSE).

## Changelog

See [CHANGELOG.md](CHANGELOG.md) for release history.