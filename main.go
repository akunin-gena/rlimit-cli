package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("rlimit", flag.ContinueOnError)
	fs.SetOutput(stderr)
	rate := fs.Float64("rate", 5, "tokens added per second")
	burst := fs.Float64("burst", 10, "maximum tokens per key")
	asJSON := fs.Bool("json", false, "emit a JSON snapshot")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	limiter, err := NewLimiter(*rate, *burst)
	if err != nil {
		fmt.Fprintln(stderr, "rlimit:", err)
		return 2
	}

	keys, err := readKeys(fs.Args(), stdin)
	if err != nil {
		fmt.Fprintln(stderr, "rlimit:", err)
		return 2
	}
	if len(keys) == 0 {
		fmt.Fprintln(stderr, "rlimit: provide keys as arguments or on stdin")
		return 2
	}

	for _, key := range keys {
		d := limiter.Allow(key)
		if *asJSON {
			continue
		}
		state := "allowed"
		if !d.Allowed {
			state = "rejected"
		}
		fmt.Fprintf(stdout, "%s key=%s remaining=%.2f\n", state, d.Key, d.Remaining)
	}

	snap := limiter.Snapshot()
	if *asJSON {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(snap); err != nil {
			fmt.Fprintln(stderr, "rlimit:", err)
			return 1
		}
		return 0
	}

	fmt.Fprintf(stdout, "summary allowed=%d rejected=%d keys=%d\n", snap.Allowed, snap.Rejected, len(snap.Keys))
	return 0
}

func readKeys(args []string, stdin io.Reader) ([]string, error) {
	if len(args) > 0 {
		keys := make([]string, 0, len(args))
		for _, arg := range args {
			key := strings.TrimSpace(arg)
			if key != "" {
				keys = append(keys, key)
			}
		}
		return keys, nil
	}

	scanner := bufio.NewScanner(stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var keys []string
	for scanner.Scan() {
		key := strings.TrimSpace(scanner.Text())
		if key != "" {
			keys = append(keys, key)
		}
	}
	return keys, scanner.Err()
}
