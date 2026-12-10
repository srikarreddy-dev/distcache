package cluster

import "sync"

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
