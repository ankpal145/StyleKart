package main

import (
	"fmt"
	"os"

	reconcilercmd "github.com/stylekart/inventory-system/cmd/reconciler"
	"github.com/stylekart/inventory-system/cmd/server"
	"github.com/stylekart/inventory-system/config"
	"github.com/stylekart/inventory-system/pkg/logger"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]
	config.Load(os.Args)
	cfg := config.NewConfig(command)

	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	log, err := logger.SetupLogger(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "logger error: %v\n", err)
		os.Exit(1)
	}

	var runErr error

	switch command {
	case "server":
		log.Info("starting stylekart in server mode")
		runErr = server.Start(cfg, log)

	case "reconciler":
		jsonOut := false
		for _, arg := range os.Args[2:] {
			if arg == "-json" || arg == "--json" {
				jsonOut = true
			}
		}
		log.Info("starting stylekart in reconciler mode")
		runErr = reconcilercmd.Start(cfg, log, jsonOut)

	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", command)
		printUsage()
		os.Exit(1)
	}

	if runErr != nil {
		log.Error("fatal error", "command", command, "error", runErr.Error())
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, `StyleKart Inventory System

Usage:
  stylekart <command> [config-profile]

Commands:
  server      Start the HTTP API server
  reconciler  Run inventory reconciliation (one-shot or scheduled)

Config:
  Place YAML profiles in ./profiles/ directory.
  Default profile: static.yml
  Override: stylekart server static
  Environment variables override YAML values.

  Set reconciler_interval_ms > 0 to run reconciler as embedded scheduler.
  Set reconciler_interval_ms = 0 (default) for one-shot mode (use with k8s CronJob).

Examples:
  stylekart server
  stylekart reconciler
  stylekart reconciler -json
  RECONCILER_INTERVAL_MS=86400000 stylekart reconciler  # daily scheduler`)
}
