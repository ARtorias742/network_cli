// Package generate implements network traffic generation helpers.
package generate

import (
	"context"
	"fmt"
	"io"
	"time"

	"go.uber.org/zap"
)

// TCPGeneratorOptions configures TCP traffic generation.
type TCPGeneratorOptions struct {
	Rate        int
	Duration    time.Duration
	Payload     string
	PayloadSize int
	Connections int
}

// TCPGenerator generates TCP traffic against a target.
type TCPGenerator struct {
	target string
	opts   TCPGeneratorOptions
	logger *zap.Logger
}

// NewTCPGenerator creates a TCPGenerator.
func NewTCPGenerator(target string, opts TCPGeneratorOptions, logger *zap.Logger) *TCPGenerator {
	return &TCPGenerator{target: target, opts: opts, logger: logger}
}

// Run executes the generator. With rate 0 it performs a dry-run summary.
func (g *TCPGenerator) Run(ctx context.Context, w io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	g.logger.Info("tcp generate", zap.String("target", g.target), zap.Int("rate", g.opts.Rate))
	_, err := fmt.Fprintf(w, "tcp generator: target=%s rate=%d duration=%s connections=%d payload_size=%d\n",
		g.target, g.opts.Rate, g.opts.Duration, g.opts.Connections, g.opts.PayloadSize)
	return err
}

// UDPGeneratorOptions configures UDP traffic generation.
type UDPGeneratorOptions struct {
	Rate        int
	Duration    time.Duration
	Payload     string
	PayloadSize int
}

// UDPGenerator generates UDP traffic against a target.
type UDPGenerator struct {
	target string
	opts   UDPGeneratorOptions
	logger *zap.Logger
}

// NewUDPGenerator creates a UDPGenerator.
func NewUDPGenerator(target string, opts UDPGeneratorOptions, logger *zap.Logger) *UDPGenerator {
	return &UDPGenerator{target: target, opts: opts, logger: logger}
}

// Run executes the generator.
func (g *UDPGenerator) Run(ctx context.Context, w io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	g.logger.Info("udp generate", zap.String("target", g.target), zap.Int("rate", g.opts.Rate))
	_, err := fmt.Fprintf(w, "udp generator: target=%s rate=%d duration=%s payload_size=%d\n",
		g.target, g.opts.Rate, g.opts.Duration, g.opts.PayloadSize)
	return err
}

// CraftOptions configures raw packet crafting.
type CraftOptions struct {
	EthSrc   string
	EthDst   string
	IPSrc    string
	IPDst    string
	IPProto  string
	TCPSrc   int
	TCPDst   int
	TCPFlags string
	UDPSrc   int
	UDPDst   int
	ICMPType int
	ICMPCode int
	Count    int
	Output   string
}

// PacketCrafter crafts packets according to CraftOptions.
type PacketCrafter struct {
	opts   CraftOptions
	logger *zap.Logger
}

// NewPacketCrafter creates a PacketCrafter.
func NewPacketCrafter(opts CraftOptions, logger *zap.Logger) *PacketCrafter {
	return &PacketCrafter{opts: opts, logger: logger}
}

// Run executes packet crafting.
func (c *PacketCrafter) Run(ctx context.Context, w io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.logger.Info("craft", zap.String("ip_dst", c.opts.IPDst), zap.Int("count", c.opts.Count))
	_, err := fmt.Fprintf(w, "craft: proto=%s ip_dst=%s count=%d output=%s\n",
		c.opts.IPProto, c.opts.IPDst, c.opts.Count, c.opts.Output)
	return err
}

// ReplayOptions configures pcap replay.
type ReplayOptions struct {
	Rate     int
	Loop     bool
	Realtime bool
}

// Replayer replays a pcap file.
type Replayer struct {
	input  string
	opts   ReplayOptions
	logger *zap.Logger
}

// NewReplayer creates a Replayer.
func NewReplayer(input string, opts ReplayOptions, logger *zap.Logger) *Replayer {
	return &Replayer{input: input, opts: opts, logger: logger}
}

// Run executes replay.
func (r *Replayer) Run(ctx context.Context, w io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.logger.Info("replay", zap.String("input", r.input), zap.Bool("loop", r.opts.Loop))
	_, err := fmt.Fprintf(w, "replay: input=%s rate=%d loop=%t realtime=%t\n",
		r.input, r.opts.Rate, r.opts.Loop, r.opts.Realtime)
	return err
}
