package cluster

import (
    "sync"
    "testing"
)

func TestNodeDiagnostics(t *testing.T) {
    d := newDiagnostics([]string{"a", "b"})
    var wg sync.WaitGroup
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            d.record("a", true)
        }()
    }
    wg.Wait()
    d.record("unknown", false)
    snapshot := d.Snapshot()
    if len(snapshot) != 2 || snapshot["a"] != (NodeDiagnostics{100, 100}) {
        t.Fatalf("bad snapshot: %+v", snapshot)
    }
    delete(snapshot, "a")
    if len(d.Snapshot()) != 2 {
        t.Fatal("snapshot mutated live counters")
    }
}
