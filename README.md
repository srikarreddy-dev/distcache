# DistCache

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
