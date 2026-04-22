// Copyright 2024 The go-ethereum Authors
// This file is part of go-ethereum.

package main

import (
	"fmt"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/urfave/cli/v2"
)

// ----- v4 single-shot -----

var discv4FindnodeCommand = &cli.Command{
	Name:      "findnode",
	Usage:     "Sends a single FINDNODE (random target) and prints the response",
	Action:    discv4Findnode,
	ArgsUsage: "<node>",
	Flags:     discoveryNodeFlags,
}

func discv4Findnode(ctx *cli.Context) error {
	n := getNodeArg(ctx)
	disc, _ := startV4(ctx)
	defer disc.Close()

	start := time.Now()
	nodes, err := disc.FindnodeRandom(n)
	if err != nil {
		return fmt.Errorf("findnode failed: %v", err)
	}
	fmt.Printf("findnode RTT %v, %d neighbors:\n", time.Since(start), len(nodes))
	for _, x := range nodes {
		fmt.Println(" ", x)
	}
	return nil
}

// ----- v5 single-shot -----

var discv5FindnodeCommand = &cli.Command{
	Name:      "findnode",
	Usage:     "Sends a single v5 FINDNODE and prints the response",
	Action:    discv5Findnode,
	ArgsUsage: "<node>",
	Flags:     discoveryNodeFlags,
}

func discv5Findnode(ctx *cli.Context) error {
	n := getNodeArg(ctx)
	disc, _ := startV5(ctx)
	defer disc.Close()

	start := time.Now()
	nodes, err := disc.Findnode(n, []uint{256})
	if err != nil {
		return fmt.Errorf("findnode failed: %v", err)
	}
	fmt.Printf("findnode RTT %v, %d nodes:\n", time.Since(start), len(nodes))
	for _, x := range nodes {
		fmt.Println(" ", x)
	}
	return nil
}

var discv5TalkCommand = &cli.Command{
	Name:      "talk",
	Usage:     "Sends a single v5 TALKREQUEST and prints the response",
	Action:    discv5Talk,
	ArgsUsage: "<node>",
	Flags:     discoveryNodeFlags,
}

func discv5Talk(ctx *cli.Context) error {
	n := getNodeArg(ctx)
	disc, _ := startV5(ctx)
	defer disc.Close()

	start := time.Now()
	resp, err := disc.TalkRequest(n, "dos", []byte("dos"))
	if err != nil {
		return fmt.Errorf("talk failed: %v", err)
	}
	fmt.Printf("talk RTT %v, response %d bytes: %x\n", time.Since(start), len(resp), resp)
	return nil
}

// ----- DoS continuous -----

// runDoS spawns `parallel` goroutines, each calling fn in a tight loop until
// the user interrupts (Ctrl+C). It prints sent/error counters every second.
func runDoS(name string, parallel int, fn func() error) error {
	if parallel <= 0 {
		parallel = 1
	}
	var sent, errs uint64
	stop := make(chan struct{})

	for i := 0; i < parallel; i++ {
		go func() {
			for {
				select {
				case <-stop:
					return
				default:
				}
				if err := fn(); err != nil {
					atomic.AddUint64(&errs, 1)
				} else {
					atomic.AddUint64(&sent, 1)
				}
			}
		}()
	}

	sigc := make(chan os.Signal, 1)
	signal.Notify(sigc, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigc)
	tick := time.NewTicker(time.Second)
	defer tick.Stop()

	fmt.Printf("Starting %s DoS (parallel=%d). Press Ctrl+C to stop.\n", name, parallel)
	start := time.Now()
	var lastSent uint64
	for {
		select {
		case <-sigc:
			close(stop)
			fmt.Printf("\nStopped %s after %v: total sent=%d errs=%d\n",
				name, time.Since(start).Round(time.Millisecond),
				atomic.LoadUint64(&sent), atomic.LoadUint64(&errs))
			return nil
		case <-tick.C:
			s := atomic.LoadUint64(&sent)
			e := atomic.LoadUint64(&errs)
			fmt.Printf("[%s] sent=%d (+%d/s) errs=%d\n", name, s, s-lastSent, e)
			lastSent = s
		}
	}
}

var dosParallelFlag = &cli.IntFlag{
	Name:  "parallel",
	Usage: "Number of concurrent senders",
	Value: 1,
}

func dosFlags() []cli.Flag {
	out := make([]cli.Flag, 0, len(discoveryNodeFlags)+1)
	out = append(out, discoveryNodeFlags...)
	out = append(out, dosParallelFlag)
	return out
}

// v4 continuous

var discv4PingDosCommand = &cli.Command{
	Name:      "pingdos",
	Usage:     "Floods a node with v4 PING messages until interrupted",
	Action:    discv4PingDos,
	ArgsUsage: "<node>",
	Flags:     dosFlags(),
}

func discv4PingDos(ctx *cli.Context) error {
	n := getNodeArg(ctx)
	disc, _ := startV4(ctx)
	defer disc.Close()
	return runDoS("v4 ping", ctx.Int(dosParallelFlag.Name),
		func() error { return disc.SendPingRaw(n) })
}

var discv4FindnodeDosCommand = &cli.Command{
	Name:      "findnodedos",
	Usage:     "Floods a node with v4 FINDNODE messages until interrupted",
	Action:    discv4FindnodeDos,
	ArgsUsage: "<node>",
	Flags:     dosFlags(),
}

func discv4FindnodeDos(ctx *cli.Context) error {
	n := getNodeArg(ctx)
	disc, _ := startV4(ctx)
	defer disc.Close()
	return runDoS("v4 findnode", ctx.Int(dosParallelFlag.Name),
		func() error { return disc.SendFindnodeRaw(n) })
}

var discv4RequestEnrDosCommand = &cli.Command{
	Name:      "requestenrdos",
	Usage:     "Floods a node with v4 ENRREQUEST messages until interrupted",
	Action:    discv4RequestEnrDos,
	ArgsUsage: "<node>",
	Flags:     dosFlags(),
}

func discv4RequestEnrDos(ctx *cli.Context) error {
	n := getNodeArg(ctx)
	disc, _ := startV4(ctx)
	defer disc.Close()
	return runDoS("v4 enrrequest", ctx.Int(dosParallelFlag.Name),
		func() error { return disc.SendENRRequestRaw(n) })
}

// v5 continuous

var discv5PingDosCommand = &cli.Command{
	Name:      "pingdos",
	Usage:     "Floods a node with v5 PING messages until interrupted",
	Action:    discv5PingDos,
	ArgsUsage: "<node>",
	Flags:     dosFlags(),
}

func discv5PingDos(ctx *cli.Context) error {
	n := getNodeArg(ctx)
	disc, _ := startV5(ctx)
	defer disc.Close()
	return runDoS("v5 ping", ctx.Int(dosParallelFlag.Name),
		func() error { return disc.SendPingRaw(n) })
}

var discv5FindnodeDosCommand = &cli.Command{
	Name:      "findnodedos",
	Usage:     "Floods a node with v5 FINDNODE messages until interrupted",
	Action:    discv5FindnodeDos,
	ArgsUsage: "<node>",
	Flags:     dosFlags(),
}

func discv5FindnodeDos(ctx *cli.Context) error {
	n := getNodeArg(ctx)
	disc, _ := startV5(ctx)
	defer disc.Close()
	return runDoS("v5 findnode", ctx.Int(dosParallelFlag.Name),
		func() error { return disc.SendFindnodeRaw(n) })
}

var discv5TalkDosCommand = &cli.Command{
	Name:      "talkdos",
	Usage:     "Floods a node with v5 TALKREQUEST messages until interrupted",
	Action:    discv5TalkDos,
	ArgsUsage: "<node>",
	Flags:     dosFlags(),
}

func discv5TalkDos(ctx *cli.Context) error {
	n := getNodeArg(ctx)
	disc, _ := startV5(ctx)
	defer disc.Close()
	payload := []byte("dos")
	return runDoS("v5 talk", ctx.Int(dosParallelFlag.Name),
		func() error { return disc.SendTalkRequestRaw(n, "dos", payload) })
}

