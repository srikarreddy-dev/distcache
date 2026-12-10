package cluster

import "sync"

// NodeDiagnostics counts transport outcomes, not cache hit or consistency guarantees.
type NodeDiagnostics struct {
    Attempts uint64
    Failures uint64
}

// Diagnostics stores counters only for a fixed set of known nodes.
type Diagnostics struct {
    mu sync.Mutex
    nodes map[string]NodeDiagnostics
}

func newDiagnostics(names []string) *Diagnostics {
    d := &Diagnostics{nodes: make(map[string]NodeDiagnostics, len(names))}
    for _, name := range names {
        d.nodes[name] = NodeDiagnostics{}
    }
    return d
}

func (d *Diagnostics) record(node string, failed bool) {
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

func (c *Cluster) NodeStats() map[string]NodeDiagnostics {
    return c.diagnostics.Snapshot()
}
