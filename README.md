# rlimit-cli

A small Go command for per-key token bucket accounting. Each key gets an independent bucket; the CLI consumes one token per request and prints whether the request was allowed.

## Motivation

Burst limits are easy to reason about when the bucket state is explicit. This tool keeps the accounting local and dependency-free so it can be used in scripts, tests, or as a reference implementation.

## Behaviour

- Buckets refill continuously at `--rate` tokens per second.
- Each bucket starts full at `--burst` tokens.
- A request consumes one token when at least one whole token is available.
- Rejected requests leave the bucket unchanged and increment that key's rejected count.
- Keys are isolated; exhausting `alpha` does not affect `beta`.
- Empty input lines are ignored.
- `--json` emits the final snapshot instead of per-request lines.

## Usage

Arguments are read as keys. If no keys are supplied, one key is read per line from stdin.

```
go run . --rate 5 --burst 10 alpha alpha alpha
```

```
allowed key=alpha remaining=9.00
allowed key=alpha remaining=8.00
allowed key=alpha remaining=7.00
summary allowed=3 rejected=0 keys=1
```

For a JSON snapshot:

```
printf 'alpha\nalpha\n' | go run . --rate 1 --burst 1 --json
```

The JSON form reports aggregate allowed and rejected counts plus a sorted key list.

## Known limits

- State is in memory and is lost when the process exits.
- Time is read from the system clock; large clock jumps can distort refill.
- The tool does not persist buckets or share them between processes.
- Fractional tokens are reported as remaining capacity, but a request needs one full token.

## Tests

```
go test ./...
```

The test suite fixes the clock and covers burst consumption, refill, key isolation, and snapshot totals.
