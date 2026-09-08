# rlimit-bucket

Per-key token bucket limiter with a stdin-driven CLI. Each key starts with a
full burst of tokens, refills at the configured rate, and every decision is
counted so you can see how much traffic was turned away.

go build -o rlimit .

printf '10.0.0.1\n10.0.0.1\n10.0.0.2\n' | ./rlimit --rate 5 --burst 2

Decisions go to stdout as `allow <key>` or `deny <key>`. The allow and reject
totals go to stderr, and exit code 2 means the flags were invalid.

go test ./...
