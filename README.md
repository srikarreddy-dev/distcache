# DistCache

**Go concurrency-safe local LRU cache.**

Version 0.1.0 — AI-assisted educational starter, not a production system.

## Run

Requires Go 1.23+.

    go test -race ./...
    go vet ./...

## Implemented scope

Mutex-protected map and doubly linked LRU list, entry-count capacity, lazy per-key TTL expiry, defensive byte-slice copying, set/get/delete. Expired entries are removed on access; unaccessed expired entries can occupy capacity. No network, replication, persistence or distributed consistency guarantee yet.

## Roadmap to v1.0

Expiration cleanup, bounded memory, TCP protocol, consistent hashing, membership, replication, failure testing, reproducible benchmark and release.

Milestones will be tested before being called complete. No paid services or credentials required.

MIT license.
