package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type cliConfig struct {
	Output     string
	Seed       string
	Size       int
	HTTP       string
	HTTPBuffer int
}

func main() {
	cfg, err := parseCLI(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		usage()
		os.Exit(2)
	}
	if cfg.Size < 128 {
		fmt.Fprintln(os.Stderr, "size must be at least 128")
		os.Exit(2)
	}
	if cfg.HTTP != "" {
		if err := RunHTTPWithBuffer(cfg.HTTP, cfg.Size, cfg.HTTPBuffer); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if cfg.Seed == "" {
		cfg.Seed = newRandomSeed()
	}

	img, err := Generate(Options{Seed: cfg.Seed, Size: cfg.Size})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := SavePNG(cfg.Output, img); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("wrote %s (seed %s)\n", cfg.Output, cfg.Seed)
}

func usage() {
	fmt.Fprintf(os.Stderr, "Usage: %s output.png [--seed value] [--size px]\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "       %s --http addr [--size px] [--http-buffer count]\n", os.Args[0])
}

func parseCLI(args []string) (cliConfig, error) {
	cfg := cliConfig{Size: 600, HTTPBuffer: defaultHTTPBufferSize}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--seed":
			if i+1 >= len(args) {
				return cliConfig{}, fmt.Errorf("--seed requires a value")
			}
			i++
			cfg.Seed = args[i]
		case strings.HasPrefix(arg, "--seed="):
			cfg.Seed = strings.TrimPrefix(arg, "--seed=")
		case arg == "--size":
			if i+1 >= len(args) {
				return cliConfig{}, fmt.Errorf("--size requires a value")
			}
			i++
			size, err := strconv.Atoi(args[i])
			if err != nil {
				return cliConfig{}, fmt.Errorf("invalid --size: %w", err)
			}
			cfg.Size = size
		case strings.HasPrefix(arg, "--size="):
			size, err := strconv.Atoi(strings.TrimPrefix(arg, "--size="))
			if err != nil {
				return cliConfig{}, fmt.Errorf("invalid --size: %w", err)
			}
			cfg.Size = size
		case arg == "--http":
			if i+1 >= len(args) {
				return cliConfig{}, fmt.Errorf("--http requires an address")
			}
			i++
			cfg.HTTP = args[i]
		case strings.HasPrefix(arg, "--http="):
			cfg.HTTP = strings.TrimPrefix(arg, "--http=")
		case arg == "--http-buffer":
			if i+1 >= len(args) {
				return cliConfig{}, fmt.Errorf("--http-buffer requires a value")
			}
			i++
			httpBuffer, err := strconv.Atoi(args[i])
			if err != nil {
				return cliConfig{}, fmt.Errorf("invalid --http-buffer: %w", err)
			}
			cfg.HTTPBuffer = httpBuffer
		case strings.HasPrefix(arg, "--http-buffer="):
			httpBuffer, err := strconv.Atoi(strings.TrimPrefix(arg, "--http-buffer="))
			if err != nil {
				return cliConfig{}, fmt.Errorf("invalid --http-buffer: %w", err)
			}
			cfg.HTTPBuffer = httpBuffer
		case strings.HasPrefix(arg, "-"):
			return cliConfig{}, fmt.Errorf("unknown option %s", arg)
		default:
			if cfg.Output != "" {
				return cliConfig{}, fmt.Errorf("only one output path is supported")
			}
			cfg.Output = arg
		}
	}
	if cfg.HTTP != "" {
		if cfg.Output != "" {
			return cliConfig{}, fmt.Errorf("output path cannot be used with --http")
		}
		if cfg.HTTPBuffer < 0 {
			return cliConfig{}, fmt.Errorf("--http-buffer cannot be negative")
		}
		return cfg, nil
	}
	if cfg.Output == "" {
		return cliConfig{}, fmt.Errorf("missing output path")
	}
	return cfg, nil
}
