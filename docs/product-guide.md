# DistCache — product guide and edition specification

**Public engineering preview; no paid edition is available.** Product focus: Loopback distributed-cache transport diagnostics. Community and the merged preview are implemented; other tier descriptions are proposed requirements.

## Setup and first workflow

Go 1.23+. Run `go test -race ./...` and `go vet ./...`; use the README loopback demo.

From a configured cluster, call `c.NodeStats()` after Set/Get operations. Each fixed node's snapshot contains Attempts and Failures; it does not contain keys, values or addresses. Snapshots are independent copies. A failed backup does not roll back a successful primary write.

## Verification and troubleshooting

- Run the README verification commands on the checked-out revision.
- [Post-merge CI evidence](https://github.com/srikarreddy-dev/distcache/actions/runs/48640356019) is historical, not a warranty.
- Reproduce with synthetic inputs. Record commit, environment, configuration and sanitized errors in bug reports. Do not upload secrets or confidential data.
- If a report is incomplete or fails, investigate rather than assuming a safe or correct result.

## Edition specification

| Edition | Scope | Release requirement |
|---|---|---|
| Community | Existing documented core | Available; version and limitations in README |
| Pro | Per-node transport and read-outcome diagnostics; replication outcome reports and consistency caveats | Preview available; remaining features require documented API, positive and negative tests, clean-install verification and versioned outputs |
| Team | Shared topology configuration, operator scopes and change history | Planned; demonstrate scope isolation, authorized collaboration, configuration history and conflict handling |
| Enterprise | Authenticated TLS transport, validated failover, recovery and independent load/security testing | Planned; threat model, least privilege, recovery/retention tests, independent review and support terms |
| Commercial/OEM | Support, integration and separately negotiated add-ons | Not offered; ownership, dependency and written agreement review required |

## Security and operational boundaries

Loopback-only best-effort replication; no consensus, persistence, authentication or TLS. Do not expose to external networks. No service-level agreement, hosted service or compliance certification is promised. Use only supported, trusted inputs.

## Licensing and distribution

Existing MIT grants remain unchanged. Publicly released preview code is not proprietary or paywalled. Future paid offerings may provide support, managed services or separately developed add-ons only after rights and dependency review. This guide sets no commercial terms, pricing, or entitlement service.

## Release checklist

- [ ] Complete remaining Pro functionality with end-to-end tests.
- [ ] Complete Team and Enterprise isolation, governance and audit controls.
- [ ] Confirm ownership and notices; obtain approval of commercial terms.
- [ ] Publish versioned artifacts, user/administrator guides and upgrade/rollback notes.
- [ ] Independently review and document support/security contact arrangements.

## Read diagnostics preview

Call `c.ReadStats()` to obtain per-node successful hit, successful miss and failed-read counts. Failed network requests are not counted as cache misses. Counts are process-local, use a fixed node set, and do not expose cache keys, payloads or addresses. Backup hits can be stale; counters do not imply replica consistency.

## Versioned review policy (local collaboration preview)

Call `cluster.ReviewHealth(c.NodeStats(), cluster.HealthPolicy{SchemaVersion:1, Revision:2, MinAttempts:2, MaxFailures:0})`. The report retains the typed thresholds and sorted per-node findings for insufficient samples or excess failures. It uses cumulative process-local counters, not a probe or time-windowed availability metric. No traffic is generated and no failover is triggered.

## Audit evidence preview

`HealthEvidence(counts, policy)` hashes the sorted review and counts, not cache contents or live health. No keys or values are exported. Retain the digest independently; no signatures or durable audit store.

## Release source inventory

Run `python3 tools/release_inventory.py > /tmp/source-inventory.json` from a clean repository root and `python3 tools/release_inventory.py --verify /tmp/source-inventory.json` against the same revision. CI tests the inventory tool and archives a bounded, deterministic manifest of tracked regular files, Git blob IDs and SHA-256 hashes of checkout bytes. Dirty tracked files and unsupported file types fail closed; untracked files are intentionally excluded. This requires a trusted checkout with no concurrent writer, and line-ending conversion can change hashes. It is a source inventory, not a dependency SBOM, signed provenance, reproducible binary build or security certification. Retain the manifest independently.
