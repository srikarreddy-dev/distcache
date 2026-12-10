package cluster

import (
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "errors"
    "sort"
    "sync"
)

// NodeDiagnostics counts transport outcomes, not cache hit or consistency guarantees.
type NodeDiagnostics struct {
    Attempts uint64
    Failures uint64
}

// ReadDiagnostics distinguishes successful misses from failed read requests.
type ReadDiagnostics struct {
    Hits uint64
    Misses uint64
    Failures uint64
}

// Diagnostics stores counters only for a fixed set of known nodes.
type Diagnostics struct {
    mu sync.Mutex
    nodes map[string]NodeDiagnostics
    reads map[string]ReadDiagnostics
}

func newDiagnostics(names []string) *Diagnostics {
    d := &Diagnostics{nodes: make(map[string]NodeDiagnostics, len(names)), reads: make(map[string]ReadDiagnostics, len(names))}
    for _, name := range names {
        d.nodes[name] = NodeDiagnostics{}
        d.reads[name] = ReadDiagnostics{}
    }
    return d
}

func (d *Diagnostics) record(node string, failed bool) {
    d.recordOutcome(node, failed, false, false)
}

func (d *Diagnostics) recordOutcome(node string, failed, read, found bool) {
    d.mu.Lock()
    defer d.mu.Unlock()
    value, ok := d.nodes[node]
    if !ok {
        return
    }
    value.Attempts++
    if failed {
        value.Failures++
    }
    d.nodes[node] = value
    if read {
        counts := d.reads[node]
        if failed {
            counts.Failures++
        } else if found {
            counts.Hits++
        } else {
            counts.Misses++
        }
        d.reads[node] = counts
    }
}

// Snapshot returns an independent copy without keys, values or endpoints.
func (d *Diagnostics) Snapshot() map[string]NodeDiagnostics {
    d.mu.Lock()
    defer d.mu.Unlock()
    result := make(map[string]NodeDiagnostics, len(d.nodes))
    for k, v := range d.nodes {
        result[k] = v
    }
    return result
}

// ReadStats returns a defensive copy of the per-node read counters.
func (c *Cluster) ReadStats() map[string]ReadDiagnostics {
    d := c.diagnostics
    d.mu.Lock()
    defer d.mu.Unlock()
    result := make(map[string]ReadDiagnostics, len(d.reads))
    for k, v := range d.reads {
        result[k] = v
    }
    return result
}

func (c *Cluster) NodeStats() map[string]NodeDiagnostics {
    return c.diagnostics.Snapshot()
}


// HealthPolicy evaluates cumulative transport counts, not a live health probe.
type HealthPolicy struct {
    SchemaVersion int
    Revision int
    MinAttempts uint64
    MaxFailures uint64
}

type NodeHealth struct {
    Node string
    Counts NodeDiagnostics
    Findings []string
}

type HealthReview struct {
    Policy HealthPolicy
    Nodes []NodeHealth
    Passed bool
}

func ReviewHealth(counts map[string]NodeDiagnostics, policy HealthPolicy) (HealthReview, error) {
    if policy.SchemaVersion != 1 || policy.Revision < 1 || policy.MinAttempts == 0 ||
        len(counts) == 0 || len(counts) > 64 {
        return HealthReview{}, errors.New("invalid health review")
    }
    names := make([]string, 0, len(counts))
    for name, value := range counts {
        if name == "" || value.Failures > value.Attempts {
            return HealthReview{}, errors.New("invalid counters")
        }
        names = append(names, name)
    }
    sort.Strings(names)
    report := HealthReview{Policy: policy, Passed: true, Nodes: []NodeHealth{}}
    for _, name := range names {
        value := counts[name]
        findings := []string{}
        if value.Attempts < policy.MinAttempts { findings = append(findings, "insufficient_samples") }
        if value.Failures > policy.MaxFailures { findings = append(findings, "failure_limit") }
        if len(findings) > 0 { report.Passed = false }
        report.Nodes = append(report.Nodes, NodeHealth{name, value, findings})
    }
    return report, nil
}

// HealthEvidence fingerprints the redacted review using Go JSON struct encoding.
func HealthEvidence(counts map[string]NodeDiagnostics, policy HealthPolicy) (HealthReview, string, error) {
    review, err := ReviewHealth(counts, policy)
    if err != nil { return HealthReview{}, "", err }
    raw, err := json.Marshal(review)
    if err != nil { return HealthReview{}, "", err }
    digest := sha256.Sum256(raw)
    return review, hex.EncodeToString(digest[:]), nil
}
