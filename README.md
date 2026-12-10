# DistCache

## v0.9.0 development preview

Local TCP client, static network sharding, best-effort primary/backup writes with separate acknowledgements, explicit backup reads, metrics and measured loopback benchmark. See [milestones and limits](docs/v0.9.md). AI-assisted educational implementation.

## v0.4.0 milestone

Immutable SHA-256 consistent-hash ring with virtual nodes and deterministic routing; local Sharded cache dispatches to separate bounded cache instances. Membership changes require constructing a new ring; no migration or network replication.

## v0.3.0 milestone

Local TCP JSON-lines server with bounded requests, connection deadlines and capped concurrent connections. No TLS/auth or distributed replication; bind to loopback only.
Run `go run ./cmd/distcache`. Send JSON lines with op, key, base64 value and ttl_ms.

**Go concurrency-safe local LRU cache.**

Version 0.2.0 — AI-assisted educational project, not a production distributed cache.

## Run

    go test -race ./...
    go vet ./...
    go test -bench=. ./cache

## Implemented scope

- Mutex-protected map and doubly linked LRU list.
- Entry-count capacity and defensive byte-slice copies.
- Lazy per-key TTL expiration on Get.
- Explicit PurgeExpired cleanup and item/capacity statistics.
- Optional bounded-lifetime background sweeper with idempotent Close.
- Race-detector tests, fake-clock tests and benchmark harness.

Expired entries can occupy capacity until accessed or swept. Close stops the sweeper but intentionally leaves the cache usable. There is no TCP protocol, persistence, sharding, replication, consensus, distributed consistency or memory-byte accounting. This is a single-process cache implementation, not Redis.
