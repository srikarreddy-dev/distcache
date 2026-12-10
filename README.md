# DistCache

[Product guide and edition roadmap](docs/product-guide.md) — usage, limits and planned commercial tiers.

**A Go cache and distributed-systems learning laboratory.**  
**Version:** 1.0.0-rc.1 · **Status:** Release candidate, not a production distributed cache.

DistCache evolves from a concurrency-safe in-process LRU cache into a bounded TCP protocol and a small best-effort sharding/replication experiment.

## Capabilities

- Mutex-protected LRU cache with TTL expiration and defensive byte-slice copies.
- Bounded TCP JSON-lines protocol with connection deadlines and concurrent-connection limits.
- SHA-256 consistent-hash ring with virtual nodes and deterministic key routing.
- Explicit primary/backup write acknowledgements and opt-in backup reads.
- Attempt/failure counters, race tests and a loopback replication benchmark.

## Quick start

Requires Go 1.23+.

\`\`\`bash
go test -race ./...
go vet ./...
go run ./cmd/distcache
go test -run '^$' -bench BenchmarkReplicatedLoopback -benchtime=200x ./cluster
\`\`\`

## Architecture and limits

The network client accepts numeric loopback addresses only. Replication is sequential and best-effort: a failed backup does not roll back a successful primary write. Independent caches can expire or evict data differently. There is no automatic repair, failover, migration, consensus, persistence, authentication or TLS. This is not Redis and must not be exposed as a production network service.

See [v0.9 implementation notes](docs/v0.9.md) and the [v1.0 release gate](docs/v1.0-release-checklist.md).

## License

MIT; see [LICENSE](LICENSE).
