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

## Configuration Deep Dive

### Configuration File Structure

Configuration file: `~/.config/network-cli/config.yaml`

```yaml
# Network interface
default_interface: eth0

# Packet capture settings
capture:
  snaplen: 65535              # Max bytes per packet
  promiscuous: true           # Promiscuous mode
  buffer_size: 1048576        # Kernel buffer (1MB)
  timeout: 1000               # Read timeout (ms)
  bpf_filter: ""              # Default BPF filter

# Output formatting
output:
  default_format: json        # json, csv, pcap, table
  timestamp_format: rfc3339   # rfc3339, unix, unix_ms
  pretty_print: true          # Indented JSON
  colorize: true              # Terminal colors

# Network diagnostics defaults
diagnostics:
  ping:
    timeout: 2s               # Per-packet timeout
    count: 4                  # Default packet count
    interval: 1s              # Interval between packets
    packet_size: 56           # ICMP payload size
  traceroute:
    max_hops: 30              # Maximum TTL
    timeout: 2s               # Per-hop timeout
    queries: 3                # Probes per hop
    protocol: udp             # udp, icmp, tcp
    port: 33434               # Base UDP port
  portscan:
    rate: 1000                # Packets per second
    timeout: 2s               # Connection timeout
    retries: 1                # Retry attempts
    ping_first: true          # Ping before scan
  dns:
    server: ""                # Custom resolver
    timeout: 5s               # Query timeout
    retries: 2                # Retry attempts
  iperf3:
    port: 5201                # Server port
    duration: 10s             # Test duration
    parallel: 1               # Parallel streams

# Traffic generation defaults
generation:
  default_rate: 1000          # Packets/second
  default_duration: 30s       # Test duration
  tcp:
    connections: 1            # Concurrent connections
  udp:
    payload_size: 512         # Payload bytes

# Logging
logging:
  level: info                 # debug, info, warn, error
  format: console             # console, json
  output: stderr              # stderr, stdout, file
  file_path: ""               # Log file path
```

### Environment Variable Overrides

All config values can be overridden via environment variables:

```bash
# Interface
NETWORK_CLI_INTERFACE=eth1

# Capture
NETWORK_CLI_CAPTURE_SNAPLEN=128
NETWORK_CLI_CAPTURE_PROMISCUOUS=false

# Output
NETWORK_CLI_OUTPUT_FORMAT=csv
NETWORK_CLI_OUTPUT_COLORIZE=false

# Diagnostics
NETWORK_CLI_DIAGNOSTICS_PING_TIMEOUT=5s
NETWORK_CLI_DIAGNOSTICS_PORTSCAN_RATE=500

# Logging
NETWORK_CLI_LOGGING_LEVEL=debug
NETWORK_CLI_LOGGING_FORMAT=json
```

### Profile-Based Configuration

Create named profiles for different environments:

```yaml
# ~/.config/network-cli/profiles.yaml
profiles:
  home:
    default_interface: wlan0
    capture:
      bpf_filter: "not port 22"
  work:
    default_interface: eth0
    capture:
      bpf_filter: "tcp port 443"
    diagnostics:
      portscan:
        rate: 100
  lab:
    default_interface: eth1
    diagnostics:
      portscan:
        rate: 10000
```

Switch profiles:
```bash
network-cli --profile home capture -i wlan0
network-cli --profile work portscan 10.0.0.0/8
```

## Testing Strategy

### Test Structure

```
network-cli/
├── internal/
│   ├── capture/
│   │   ├── capture.go
│   │   └── capture_test.go          # Unit tests
│   ├── dissect/
│   │   ├── dissect.go
│   │   └── dissect_test.go          # Protocol tests
│   ├── diag/
│   │   ├── diag.go
│   │   └── diag_test.go             # Diagnostic tests
│   └── generate/
│       ├── generate.go
│       └── generate_test.go         # Generator tests
├── pkg/
│   ├── config/
│   │   ├── config.go
│   │   └── config_test.go           # Config tests
│   └── dissector/
│       ├── dissector.go
│       └── dissector_test.go        # Plugin tests
└── tests/
    ├── unit/                        # Pure Go unit tests
    ├── integration/                 # Requires NET_RAW
    │   ├── capture_integration_test.go
    │   ├── diag_integration_test.go
    │   └── generate_integration_test.go
    └── e2e/                         # Full CLI workflows
        ├── capture_e2e_test.go
        ├── diag_e2e_test.go
        └── generate_e2e_test.go
```

### Unit Tests

```bash
# Run all unit tests
go test ./internal/... ./pkg/... -v

# With race detector
go test -race ./internal/... ./pkg/...

# With coverage
go test -coverprofile=coverage.out ./internal/... ./pkg/...
go tool cover -html=coverage.out

# Specific package
go test ./internal/capture -v -run TestCapture

# Benchmark
go test -bench=. ./internal/capture
```

### Integration Tests (Require NET_RAW)

```bash
# Run with sudo (required for raw sockets)
sudo -E go test -tags=integration ./tests/integration/... -v

# Specific integration test
sudo -E go test -tags=integration ./tests/integration -run TestCaptureLive -v
```

**Test Requirements**:

| Test Type | Requirements |
|---|---|
| Unit | None |
| Integration | `sudo`, `libpcap-dev` |
| E2E | `sudo`, Docker |

### E2E Tests

```bash
# Build first
go build -o bin/network-cli ./cmd/network-cli

# Run E2E tests
sudo -E go test -tags=e2e ./tests/e2e/... -v
```

### Test Helpers

```go
// tests/testutil/helper.go
package testutil

import (
    "net"
    "testing"
)

// RequireRoot skips test if not root
func RequireRoot(t *testing.T) {
    if os.Geteuid() != 0 {
        t.Skip("test requires root privileges")
    }
}

// GetFreePort returns an available port
func GetFreePort(t *testing.T) int {
    l, err := net.Listen("tcp", "127.0.0.1:0")
    if err != nil {
        t.Fatal(err)
    }
    defer l.Close()
    return l.Addr().(*net.TCPAddr).Port
}

// CreateTempPcap creates a test pcap file
func CreateTempPcap(t *testing.T, packets []gopacket.Packet) string {
    f, err := os.CreateTemp("", "test-*.pcap")
    if err != nil {
        t.Fatal(err)
    }
    w := pcapgo.NewWriter(f)
    w.WriteFileHeader(65535, layers.LinkTypeEthernet)
    for _, p := range packets {
        w.WritePacket(p.Metadata().CaptureInfo, p.Data())
    }
    f.Close()
    return f.Name()
}
```

### CI Pipeline

```yaml
# .github/workflows/test.yml
name: Test
on: [push, pull_request]
jobs:
  unit:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: '1.22' }
      - run: go test ./internal/... ./pkg/... -race
      - run: go test -coverprofile=coverage.out ./internal/... ./pkg/...
      - uses: codecov/codecov-action@v4

  integration:
    runs-on: ubuntu-latest
    needs: unit
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: '1.22' }
      - name: Install libpcap
        run: sudo apt-get update && sudo apt-get install -y libpcap-dev
      - run: sudo -E go test -tags=integration ./tests/integration/...

  e2e:
    runs-on: ubuntu-latest
    needs: integration
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: '1.22' }
      - run: go build -o bin/network-cli ./cmd/network-cli
      - run: sudo -E go test -tags=e2e ./tests/e2e/...
```

## Deployment

### Binary Distribution

```bash
# Build for all platforms
go build -ldflags="-s -w" -o bin/network-cli-linux-amd64 ./cmd/network-cli
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o bin/network-cli-windows-amd64.exe ./cmd/network-cli
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o bin/network-cli-darwin-arm64 ./cmd/network-cli

# Create release archives
tar -czf network-cli-linux-amd64.tar.gz -C bin network-cli-linux-amd64
zip network-cli-windows-amd64.zip bin/network-cli-windows-amd64.exe
```

### GoReleaser Configuration

```yaml
# .goreleaser.yml
project_name: network-cli
builds:
  - id: network-cli
    main: ./cmd/network-cli/main.go
    binary: network-cli
    flags:
      - -trimpath
    ldflags:
      - -s -w
      - -X main.version={{.Version}}
      - -X main.commit={{.Commit}}
      - -X main.buildDate={{.Date}}
    goos:
      - linux
      - windows
      - darwin
    goarch:
      - amd64
      - arm64
archives:
  - format: tar.gz
    name_template: '{{ .ProjectName }}_{{ .Version }}_{{ .Os }}_{{ .Arch }}'
checksum:
  name_template: '{{ .ProjectName }}_{{ .Version }}_checksums.txt'
changelog:
  sort: asc
  filters:
    exclude:
      - '^docs:'
      - '^test:'
      - '^chore:'
      - '^ci:'
      - Merge pull request
      - Merge branch
release:
  github:
    owner: ARtorias742
    name: network_cli
```

### Docker Distribution

```dockerfile
# Dockerfile
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -ldflags="-s -w" -o network-cli ./cmd/network-cli

FROM alpine:latest
RUN apk --no-cache add libpcap
COPY --from=builder /app/network-cli /usr/local/bin/
ENTRYPOINT ["network-cli"]
```

```bash
# Build and push
docker build -t ghcr.io/artorias742/network-cli:latest .
docker push ghcr.io/artorias742/network-cli:latest

# Run with NET_RAW
docker run --rm --cap-add=NET_RAW --net=host \
  ghcr.io/artorias742/network-cli capture -i eth0
```

### Homebrew Formula

```ruby
# Formula/network-cli.rb
class NetworkCli < Formula
  desc "Advanced network CLI tool for packet capture and diagnostics"
  homepage "https://github.com/ARtorias742/network_cli"
  url "https://github.com/ARtorias742/network_cli/archive/refs/tags/v1.0.0.tar.gz"
  sha256 "..."
  license "GPL-3.0-or-later"
  head "https://github.com/ARtorias742/network_cli.git", branch: "main"

  depends_on "go" => :build
  depends_on "libpcap"

  def install
    system "go", "build", *std_go_args(ldflags: "-s -w"), "./cmd/network-cli"
  end

  test do
    assert_match "network-cli", shell_output("#{bin}/network-cli --version")
  end
end
```

### Linux Package Managers

#### APT (Debian/Ubuntu)

```bash
# Create .deb package
apt install golang-go debhelper dh-golang
# Use go-deb or nfpm
nfpm package --packager deb --target .
```

#### RPM (Fedora/RHEL)

```bash
# Create .rpm package
nfpm package --packager rpm --target .
```

#### Arch Linux (AUR)

```bash
# PKGBUILD
pkgname=network-cli
pkgver=1.0.0
pkgrel=1
pkgdesc="Advanced network CLI tool"
arch=('x86_64')
url="https://github.com/ARtorias742/network_cli"
license=('GPL3')
depends=('glibc' 'libpcap')
makedepends=('go' 'git')
source=("${pkgname}-${pkgver}.tar.gz::https://github.com/ARtorias742/network_cli/archive/v${pkgver}.tar.gz")
sha256sums=('...')

build() {
  cd "${pkgname}-${pkgver}"
  export CGO_CPPFLAGS="${CPPFLAGS}"
  export CGO_CFLAGS="${CFLAGS}"
  export CGO_CXXFLAGS="${CXXFLAGS}"
  export CGO_LDFLAGS="${LDFLAGS}"
  export GOFLAGS="-buildmode=pie -trimpath -ldflags=-linkmode=external"
  go build -ldflags="-s -w" -o network-cli ./cmd/network-cli
}

package() {
  cd "${pkgname}-${pkgver}"
  install -Dm755 network-cli "${pkgdir}/usr/bin/network-cli"
}
```

### Kubernetes Deployment (Sidecar)

```yaml
# network-sidecar.yaml
apiVersion: v1
kind: Pod
metadata:
  name: app-with-network-debug
spec:
  containers:
  - name: app
    image: myapp:latest
  - name: network-cli
    image: ghcr.io/artorias742/network-cli:latest
    command: ["sleep", "infinity"]
    securityContext:
      capabilities:
        add: ["NET_RAW", "NET_ADMIN"]
    volumeMounts:
    - name: pcap-storage
      mountPath: /pcaps
  volumes:
  - name: pcap-storage
    emptyDir: {}
```

Usage:
```bash
kubectl exec -it app-with-network-debug -c network-cli -- \
  network-cli capture -i eth0 -o /pcaps/debug.pcap
```

## Security

### Capabilities & Privileges

| Operation | Required Capability |
|---|---|
| Live packet capture | `CAP_NET_RAW` |
| Packet injection | `CAP_NET_RAW` + `CAP_NET_ADMIN` |
| Traceroute (raw) | `CAP_NET_RAW` |
| Port scanning (SYN) | `CAP_NET_RAW` |
| Promiscuous mode | `CAP_NET_RAW` |
| Binding to privileged ports | `CAP_NET_BIND_SERVICE` |

### Container Security

```dockerfile
# Minimal attack surface
FROM alpine:latest
RUN apk --no-cache add libpcap

# Non-root user
RUN adduser -D -u 1000 network
USER network

# Read-only filesystem
# (Requires --read-only flag at runtime)
```

Run with minimal privileges:
```bash
docker run --rm \
  --cap-add=NET_RAW \
  --cap-drop=ALL \
  --security-opt=no-new-privileges:true \
  --read-only \
  --tmpfs /tmp \
  ghcr.io/artorias742/network-cli capture -i eth0
```

### Input Validation

All user inputs are validated:

```go
// BPF filter validation
func validateBPF(filter string) error {
    // Compile with pcap to verify syntax
    _, err := pcap.Compile(65535, layers.LinkTypeEthernet, filter, true, net.IPv4(0,0,0,0))
    return err
}

// IP address validation
func validateIP(ip string) error {
    if net.ParseIP(ip) == nil {
        return errors.New("invalid IP address")
    }
    return nil
}

// Port validation
func validatePort(port int) error {
    if port < 1 || port > 65535 {
        return errors.New("port must be 1-65535")
    }
    return nil
}
```

### Dependency Scanning

```bash
# Govulncheck (Go vulnerability scanner)
go install golang.org/x/vuln/cmd/govulncheck@latest
govulncheck ./...

# Nancy (Sonatype OSS Index)
go install github.com/sonatype-nexus-community/nancy@latest
nancy sleuth

# Trivy (container scanning)
trivy fs --severity HIGH,CRITICAL .
```

### Security Best Practices

1. **Never run as root** — Use `CAP_NET_RAW` instead
2. **Validate all inputs** — BPF filters, IPs, ports, file paths
3. **Limit capture scope** — Use BPF filters to reduce data
4. **Sanitize output** — No raw packet data in logs
5. **Update dependencies** — Weekly `go list -m -u all`
6. **Sign releases** — GPG sign binaries and checksums

## Plugin Development

### Dissector Interface

```go
// pkg/dissector/dissector.go
package dissector

import (
    "github.com/google/gopacket"
    "github.com/google/gopacket/layers"
)

// Protocol defines a protocol dissector
type Protocol struct {
    Name        string           // Display name
    Port        layers.TCPPort   // Default port
    DissectFunc DissectFunc      // Dissection function
}

// DissectFunc signature
// Returns parsed layers and metadata
func DissectFunc(packet gopacket.Packet) ([]gopacket.Layer, map[string]interface{})

// Registry
var protocols = make(map[string]Protocol)

func Register(name string, proto Protocol) {
    protocols[name] = proto
}

func Get(name string) (Protocol, bool) {
    p, ok := protocols[name]
    return p, ok
}

func List() []string {
    names := make([]string, 0, len(protocols))
    for n := range protocols {
        names = append(names, n)
    }
    return names
}
```

### Example Dissector

```go
// myproto/dissect.go
package myproto

import (
    "github.com/ARtorias742/network-cli/pkg/dissector"
    "github.com/google/gopacket"
    "github.com/google/gopacket/layers"
)

func init() {
    dissector.Register("myproto", dissector.Protocol{
        Name: "MyCustomProtocol",
        Port: 12345,
        DissectFunc: dissectMyProto,
    })
}

func dissectMyProto(packet gopacket.Packet) ([]gopacket.Layer, map[string]interface{}) {
    var metadata = make(map[string]interface{})
    var layers []gopacket.Layer

    // Application layer
    if app := packet.ApplicationLayer(); app != nil {
        payload := app.Payload()
        if len(payload) >= 4 && string(payload[:4]) == "MYPR" {
            metadata["protocol"] = "myproto"
            metadata["version"] = payload[4]
            metadata["message_type"] = payload[5]
            metadata["payload_length"] = len(payload) - 6
        }
    }

    return layers, metadata
}
```

### Building Plugin

```bash
# Build as shared library
go build -buildmode=plugin -o myproto.so ./myproto

# Load at runtime
network-cli --plugin ./myproto.so capture -i eth0
```

### Plugin Configuration

```yaml
# ~/.config/network-cli/plugins.yaml
plugins:
  - name: myproto
    path: ~/.config/network-cli/plugins/myproto.so
    enabled: true
    config:
      custom_option: value
```

## Monitoring & Observability

### Metrics Export

```go
// pkg/metrics/metrics.go
package metrics

import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

var (
    PacketsCaptured = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "network_cli_packets_captured_total",
            Help: "Total packets captured",
        },
        []string{"interface", "protocol"},
    )
    
    CaptureDuration = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "network_cli_capture_duration_seconds",
            Help: "Capture duration",
            Buckets: prometheus.DefBuckets,
        },
        []string{"operation"},
    )
    
    ActiveCaptures = promauto.NewGauge(
        prometheus.GaugeOpts{
            Name: "network_cli_active_captures",
            Help: "Number of active captures",
        },
    )
)
```

### Prometheus Endpoint

```go
// cmd/network-cli/metrics.go
func serveMetrics(addr string) {
    http.Handle("/metrics", promhttp.Handler())
    log.Fatal(http.ListenAndServe(addr, nil))
}
```

Run with metrics:
```bash
network-cli --metrics-addr :9090 capture -i eth0
```

### Grafana Dashboard

```json
{
  "dashboard": {
    "title": "network-cli Metrics",
    "panels": [
      {
        "title": "Packets Captured/s",
        "targets": [
          {"expr": "rate(network_cli_packets_captured_total[5m])", "legendFormat": "{{protocol}}"}
        ]
      },
      {
        "title": "Capture Duration",
        "targets": [
          {"expr": "histogram_quantile(0.95, rate(network_cli_capture_duration_seconds_bucket[5m]))", "legendFormat": "p95"}
        ]
      },
      {
        "title": "Active Captures",
        "targets": [
          {"expr": "network_cli_active_captures", "legendFormat": "active"}
        ]
      }
    ]
  }
}
```

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

GPL-3.0-or-later — see [LICENSE](LICENSE).

## Changelog

See [CHANGELOG.md](CHANGELOG.md) for release history.