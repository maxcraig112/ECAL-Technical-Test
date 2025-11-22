// Package app provides application-level configuration and initialization logic.
// It handles CLI argument parsing, logger setup, and dependency initialization.
package app

import (
	"flag"
	"os"

	"github.com/rs/zerolog"
)

// CLIArgs contains command-line arguments for the consumer service.
type CLIArgs struct {
	// Mode specifies the execution mode: "dry" or "live".
	Mode string
	// DurationSec specifies how long to run (0 for infinite).
	DurationSec int
}

// ParseCLIArgs parses command-line flags and returns the configuration.
func ParseCLIArgs() *CLIArgs {
	args := &CLIArgs{}

	flag.StringVar(&args.Mode, "mode", "dry", "Run mode: 'live' or 'dry' (default: dry)")
	flag.IntVar(&args.DurationSec, "duration", 60, "Run duration in seconds (0 for infinite)")

	flag.Parse()

	return args
}

// InitialiseLogger creates and configures a zerolog logger with console output.
func InitialiseLogger() zerolog.Logger {
	output := zerolog.ConsoleWriter{
		Out: os.Stdout,
	}

	return zerolog.New(output).
		With().
		Timestamp().
		Logger()
}
