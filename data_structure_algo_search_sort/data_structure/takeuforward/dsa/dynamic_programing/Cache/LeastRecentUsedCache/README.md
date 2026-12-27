A **Least Recently Used (LRU) cache** is a bounded caching policy that keeps the items accessed most recently and, when full, evicts the item that went unused for the longest time.

### How It Works

* **Cache hit (`Get` / `Check` on existing key):** Returns the stored value and promotes that entry to **most recently used (MRU)**.
* **Cache miss + space available (`Put`):** Inserts the new entry at the MRU end.
* **Cache miss + at capacity (`Put`):** Evicts the entry at the **least recently used (LRU)** end, then inserts the new entry at the MRU end.
* **Why "recently used," not "most frequently used":** A key read 1,000 times an hour ago is still evicted before a key read once a second ago.

### Data Structure & Complexity

* **Hash map (`key -> *node`):** O(1) average lookup.
* **Doubly linked list:** O(1) pointer splices to promote or unlink nodes.
* **Space:** O(capacity).

### Bugs in Your `main.go` Snippet

Even though the structure follows the same map + doubly linked list idea, your code has two concrete bugs that will panic on `main()`'s input:

1. **Broken sentinel wiring in `NewQueue()`:** `head.Left = head` instead of `tail.Left = head`, and `head.Right` is never linked back from `tail` (`tail.Left = head`). On the very first `Add`, `tmp` is `tail`, and `tmp.Left = node` sets `tail.Left`, which happens to mask part of it—until eviction.
2. **Nil-pointer dereference during eviction:** In `Add`, `c.Remove(c.Queue.Tail.Left)` runs when `Length > SIZE`. Because `Tail.Left` was never properly initialized to `Head` (and `Remove` assumes both `left` and `right` are non-nil), pushing past `SIZE` (8) items will crash with a nil-pointer dereference. Also, `Check` returns nothing (no value storage/lookup separation), and `Remove` deletes from `HasMap` before `Check` re-adds it—harmless for existing keys, just redundant.

### Where It Fits (and Where It Doesn't)

* **Good fit:** Request/session caches, DB page buffers, CPU/OS page replacement, browser back/forward history.
* **Poor fit:** Scan-heavy workloads (one-time sequential reads flush the entire cache), or workloads where long-lived hot keys must survive bursts of traffic (consider **LFU**, **ARC**, or **TinyLFU** / **W-TinyLFU**).