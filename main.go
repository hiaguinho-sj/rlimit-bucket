package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

// config holds the validated command line settings.
type config struct {
	rate  float64
	burst float64
}

// parseConfig reads --rate and --burst, rejecting non-positive values.
func parseConfig(args []string, stderr io.Writer) (config, error) {
	fs := flag.NewFlagSet("rlimit", flag.ContinueOnError)
	fs.SetOutput(stderr)
	rate := fs.Float64("rate", 5, "tokens added per key per second")
	burst := fs.Float64("burst", 10, "maximum tokens a key may hold")
	if err := fs.Parse(args); err != nil {
		return config{}, err
	}
	if *rate <= 0 {
		return config{}, fmt.Errorf("rate must be positive, got %v", *rate)
	}
	if *burst <= 0 {
		return config{}, fmt.Errorf("burst must be positive, got %v", *burst)
	}
	return config{rate: *rate, burst: *burst}, nil
}

// run reads one key per line and prints a decision for each non-empty line.
func run(l *Limiter, in io.Reader, out, errOut io.Writer) int {
	scanner := bufio.NewScanner(in)
	for scanner.Scan() {
		key := strings.TrimSpace(scanner.Text())
		if key == "" {
			continue
		}
		if l.Allow(key) {
			fmt.Fprintf(out, "allow %s\n", key)
		} else {
			fmt.Fprintf(out, "deny %s\n", key)
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(errOut, "read keys: %v\n", err)
		return 1
	}
	allowed, rejected := l.Stats()
	fmt.Fprintf(errOut, "allowed=%d rejected=%d\n", allowed, rejected)
	return 0
}

func main() {
	cfg, err := parseConfig(os.Args[1:], os.Stderr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "rlimit: %v\n", err)
		os.Exit(2)
	}
	os.Exit(run(NewLimiter(cfg.rate, cfg.burst), os.Stdin, os.Stdout, os.Stderr))
}
