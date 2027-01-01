That compiles and runs cleanly, printing **`4`**.

### Why it's `4`

Depth here is counted in **nodes** along the longest root-to-leaf path:

* `lh` (`node.Left`, value `2`): leaf → `1`
* `rh` (`node.Right`, value `3`):
* `3.Left` (`4`) → `4.Left` (`5`) → depth `2`
* `3.Right` (`6`) → depth `1`
* so `rh` = `1 + max(2, 1)` = `3`


* Root (`1`): `1 + max(1, 3)` = **`4`**

### Complexity & Notes

* **Time complexity:** $O(n)$, visiting each node once.
* **Space complexity:** $O(h)$ call stack, where $h$ is tree height ($O(\log n)$ balanced, $O(n)$ skewed).
* **Convention check:** If you ever need *edge* count instead of node count (empty tree = `-1`, single node = `0`), subtract `1` at the caller or change the `nil` base case accordingly.