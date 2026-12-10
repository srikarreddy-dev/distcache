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


func TestHealthReview(t *testing.T) {
    policy := HealthPolicy{SchemaVersion:1, Revision:2, MinAttempts:2, MaxFailures:0}
    counts := map[string]NodeDiagnostics{"b":{Attempts:1}, "a":{Attempts:2, Failures:1}}
    review, err := ReviewHealth(counts, policy)
    if err != nil || review.Passed || review.Nodes[0].Node != "a" ||
        review.Nodes[0].Findings[0] != "failure_limit" ||
        review.Nodes[1].Findings[0] != "insufficient_samples" {t.Fatal(review,err)}
    counts["a"] = NodeDiagnostics{Attempts:2}
    counts["b"] = NodeDiagnostics{Attempts:2}
    review, err = ReviewHealth(counts, policy)
    if err != nil || !review.Passed {t.Fatal(review,err)}
    if _, err := ReviewHealth(nil, policy); err == nil {t.Fatal("empty counters accepted")}
}
