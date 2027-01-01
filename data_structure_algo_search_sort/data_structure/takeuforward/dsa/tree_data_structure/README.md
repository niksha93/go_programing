A **binary tree** is a hierarchical data structure where every node has **at most two children**, usually called the **left** and **right** child.

---

### Core Terms You Asked About

| Term | Meaning | In a Binary Tree |
| --- | --- | --- |
| **Root** | The topmost node with no parent. | Entry point for traversals (`root` pointer in Go/LeetCode). |
| **Children** | Nodes directly below a given node. | At most 2: `Left` and `Right` (each can be `nil`). |
| **Leaf node** *(typo: "leadnode")* | A node with **no children** (`Left == nil && Right == nil`). | Base case for many recursive tree problems. |
| **Ancestor** | Any node on the path from the **root** up to a node (parent, grandparent, etc.). | `root` is an ancestor of every other node in the tree. |

---

### Quick Go Shape

```go
type TreeNode struct {
    Val   int
    Left  *TreeNode
    Right *TreeNode
}

```

* **Traversal order** determines how you visit them: **pre-order** (root → left → right), **in-order** (left → root → right), **post-order** (left → right → root), and **level-order** (BFS).
* **Binary Search Tree (BST)** adds an ordering rule: all values in `Left` are smaller than `Val`, and all values in `Right` are greater than `Val`.


Binary trees are usually grouped into **structural shapes** (how nodes fill the levels) and **value/ordering variants** (how keys are stored or kept balanced).

---

### 1. Structural Types (Shape & Fill Rules)

| Type | Rule | Typical Use / Note |
| --- | --- | --- |
| **Full (Strict)** | Every node has **0 or 2** children (never 1). | Expression/parse trees where operators take 2 operands. |
| **Complete** | All levels are full except possibly the last, which fills **left to right**. | Backing structure for **binary heaps** stored in arrays. |
| **Perfect** | All internal nodes have 2 children **and** all leaves are at the same depth. | Has $2^{h+1} - 1$ nodes; ideal benchmark shape. |
| **Balanced (Height-Balanced)** | For every node, ` | height(left) - height(right) |
| **Degenerate / Skewed** | Every node has only **1** child (left-skewed or right-skewed). | Degrades into a linked list with $O(n)$ lookups. |

---

### 2. Value-Ordered & Self-Balancing Types

* **Binary Search Tree (BST):** Left subtree values are smaller than the node; right subtree values are greater. Enables $O(\log n)$ average search, though unsorted inserts can skew it.
* **Self-Balancing BSTs (AVL, Red-Black):** Automatically rotate nodes on insert/delete to guarantee $O(\log n)$ worst-case height (used in ordered maps/sets and language runtimes).
* **Binary Heap (Min-Heap / Max-Heap):** A complete binary tree where each parent is smaller (min) or larger (max) than its children; powers priority queues.


# Trees in Data Structures

## Part 1: Introduction & Terminologies

### Topics Covered
1. Difference between Linear and Hierarchical data structures
2. What is a Tree?
3. Basic terminologies used in trees (root, edge, leaf, sibling, ancestor, descendant, depth, height, skew tree)

---

### 1. Linear vs. Hierarchical Data Structures

* **Linear Data Structures:** Elements are arranged sequentially.
  * Arrays
  * Linked Lists
  * Stacks
  * Queues
* **Hierarchical Data Structures:** Elements are arranged in a parent-child hierarchy.
  * Trees

---

### 2. What is a Tree?

* Similar to a linked list, except instead of each node pointing to a single next node linearly, each node can point to multiple nodes.
* A **non-linear** data structure.
* Used to represent **hierarchical** data.

---

### 3. Basic Terminologies

* **Root:** The topmost node in a tree that has no parent.
* **Edge:** The link connecting a parent node to its child node.
* **Leaf Node:** A node with no children.
* **Sibling:** Nodes that share the same parent.
* **Ancestor:** Node `P` is an ancestor of node `Q` if `P` appears on the path from the root to `Q`.

  ```text
         root
          |
          P
        /   \
       Q     Q
           /   \
          Q     Q
  ```

* **Descendant:** If node `P` is an ancestor of `Q`, then `Q` is a descendant of `P`.
* **Depth:** The length (number of edges) of the path from the root to a given node.
* **Height:** The length (number of edges) of the longest path from a given node down to a leaf node.

  ```text
             25
          /      \
        20        30
       /  \      /  \
     18    22  28    70
          /  \
        21    24
  ```

  * **Depth of node `22`:** `2` (`25 -> 20 -> 22`)
  * **Height of node `22`:** `1` (`22 -> 21` or `22 -> 24`)

* **Skewed Trees:** A tree where every node has only a left child (**Left-Skewed Tree**) or only a right child (**Right-Skewed Tree**).

---

## Part 2: Binary Trees

### Topics Covered
1. What is a Binary Tree?
2. Types of Binary Trees
3. Properties of Binary Trees
4. Structure of a Binary Tree

---

### 1. What is a Binary Tree?

A binary tree is a tree in which each parent node has **at most 2 children** (i.e., `0`, `1`, or `2` children).

```text
         1
       /   \
      2     3
           / \
          4   5
         /     \
        6       7
```

---

### 2. Types of Binary Trees

#### Strict (Proper) Binary Tree
Each node has either exactly **2 children** or **0 children** (no node has just 1 child).

```text
    1
   / \
  2   3
     / \
    4   5
   / \
  6   7
```

#### Full / Perfect Binary Tree
Every internal node has exactly **2 children**, and all leaf nodes are at the **same level**.

```text
         1
       /   \
      2     3
     / \   / \
    4   5 6   7
```

#### Complete Binary Tree
Every level, except possibly the last, is completely filled, and all nodes in the last level are as far **left** as possible.

```text
           1
         /   \
        2     3
       / \   / \
      4   5 6   7
     / \
    8   9
```

#### Balanced Binary Tree
The difference between the height of the left subtree and the right subtree for every node is at most `k` (usually `1`).

$$\vert{}\text{leftHeight} - \text{rightHeight}\vert{} \le 1$$

```text
           1
         /   \
        2     3
       /     / \
      4     6   7
     / \
    8   9
```

---

### 3. Properties of Binary Trees

* **Maximum number of nodes at level $i$:** $2^i$
  * Level 0: $2^0 = 1$
  * Level 1: $2^1 = 2$
  * Level 2: $2^2 = 4$
* **Height convention:**
  * `null` (empty tree) $\rightarrow$ height = `-1`
  * Single node (`1`) $\rightarrow$ height = `0`
  * Root with 1 level of children $\rightarrow$ height = `1`
* **Maximum number of nodes in a binary tree of height $h$** (also the exact node count of a **Full/Perfect** binary tree):
  $$2^{h+1} - 1$$
  *Example (for $h = 2$):* $2^3 - 1 = 7$ nodes.
* **Number of nodes in a Complete binary tree of height $h$:**
  Between $2^h$ and $2^{h+1} - 1$.
* **Minimum height of a binary tree with $n$ nodes:**
  $$\log_2(n + 1) - 1 \quad \text{or} \quad \lfloor \log_2(n) \rfloor$$
  *Example (for $n = 7$):* $\log_2(7 + 1) - 1 = 2$.

---

### 4. Structure of a Binary Tree

```text
          (root)
           data
         /      \
      left      right
 (left node)  (right node)
```

**Go:**
```go
type TreeNode struct {
    left  *TreeNode
    right *TreeNode
    data  int64
}
```

**Java:**
```java
class TreeNode {
    int data;
    TreeNode left;
    TreeNode right;
}
```

---

## Part 3: Binary Search Tree (BST)

### 1. Introduction

A **Binary Search Tree (BST)** is a binary tree organized so that for any given node, all values in its left subtree are smaller than the node's value, and all values in its right subtree are greater. It is primarily used to support fast binary search operations.

### 2. Properties of a BST

1. The **left subtree** of a node contains only keys **less than** the node's key.
2. The **right subtree** of a node contains only keys **greater than** the node's key.
3. Both the left and right subtrees must also be **binary search trees**.

```text
           10
         /    \
        5      14
       / \    /  \
      4   8  12  17
```

---
## Part 4: Tree Traversal

### What is Tree Traversal?

The process of visiting every node in a tree exactly once.

Starting from the root node, we can perform 3 operations:
- **D:** Process the current node (Data)
- **L:** Traverse the left subtree
- **R:** Traverse the right subtree

### Possible Traversal Orders
1. **LDR:** Left, Data, Right
2. **LRD:** Left, Right, Data
3. **DLR:** Data, Left, Right
4. **DRL:** Data, Right, Left
5. **RDL:** Right, Data, Left
6. **RLD:** Right, Left, Data

### Classification of Traversals
1. **Preorder (DLR)** Traversal
2. **Inorder (LDR)** Traversal
3. **Postorder (LRD)** Traversal
4. **Level-order Traversal** (Breadth-First Search / BFS)

---

### Example Tree (Used in Parts 5–7)

```text
           1
         /   \
        2     3
       / \   / \
      4   5 6   7
```

---

## Part 5: Preorder Traversal (`DLR`)

```text
Step 1) Process root (1)
  o/p: 1
Step 2) Process Left Subtree
  2.1) Process 2 (D)       -> o/p: 1, 2
  2.2) Process left (4)    -> o/p: 1, 2, 4
  2.3) Process right (5)   -> o/p: 1, 2, 4, 5
Step 3) Process Right Subtree
  3.1) Process 3 (D)       -> o/p: 1, 2, 4, 5, 3
  3.2) Process left (6)    -> o/p: 1, 2, 4, 5, 3, 6
  3.3) Process right (7)   -> o/p: 1, 2, 4, 5, 3, 6, 7
```

**Final Output:** `1, 2, 4, 5, 3, 6, 7`

---

## Part 6: Inorder Traversal (`LDR`)

```text
Step 1) Process Left Subtree
  1.1) Left of 2 is 4      -> o/p: 4
  1.2) Process 2 (D)       -> o/p: 4, 2
  1.3) Process right (5)   -> o/p: 4, 2, 5
Step 2) Process root (1)   -> o/p: 4, 2, 5, 1
Step 3) Process Right Subtree
  3.1) Left of 3 is 6      -> o/p: 4, 2, 5, 1, 6
  3.2) Process 3 (D)       -> o/p: 4, 2, 5, 1, 6, 3
  3.3) Process right (7)   -> o/p: 4, 2, 5, 1, 6, 3, 7
```

**Final Output:** `4, 2, 5, 1, 6, 3, 7`

---

## Part 7: Postorder Traversal (`LRD`)

```text
Step 1) Process Left Subtree
  1.1) Left of 2 is 4      -> o/p: 4
  1.2) Right of 2 is 5     -> o/p: 4, 5
  1.3) Process 2 (D)       -> o/p: 4, 5, 2
Step 2) Process Right Subtree
  2.1) Left of 3 is 6      -> o/p: 4, 5, 2, 6
  2.2) Right of 3 is 7     -> o/p: 4, 5, 2, 6, 7
  2.3) Process 3 (D)       -> o/p: 4, 5, 2, 6, 7, 3
Step 3) Process root (1)   -> o/p: 4, 5, 2, 6, 7, 3, 1
```

**Final Output:** `4, 5, 2, 6, 7, 3, 1`

---

## Part 8: Level-Order Traversal (BFS)

Level-order traversal (Breadth-First Search) visits nodes level by level from top to bottom, left to right, using a FIFO queue.

### Example Tree

```text
           1
         /   \
        2     3
       / \   / \
      4   5 6   7
```

### Step-by-Step Trace

| Step | Action | Queue State | Output So Far |
| :--- | :--- | :--- | :--- |
| 1 | Enqueue root (`1`) | `[1]` | `[]` |
| 2 | Dequeue `1`, enqueue `2, 3` | `[2, 3]` | `[1]` |
| 3 | Dequeue `2`, enqueue `4, 5` | `[3, 4, 5]` | `[1, 2]` |
| 4 | Dequeue `3`, enqueue `6, 7` | `[4, 5, 6, 7]` | `[1, 2, 3]` |
| 5 | Dequeue `4` | `[5, 6, 7]` | `[1, 2, 3, 4]` |
| 6 | Dequeue `5` | `[6, 7]` | `[1, 2, 3, 4, 5]` |
| 7 | Dequeue `6` | `[7]` | `[1, 2, 3, 4, 5, 6]` |
| 8 | Dequeue `7` | `[]` | `[1, 2, 3, 4, 5, 6, 7]` |

**Final Output:** `1, 2, 3, 4, 5, 6, 7`

### Complexity

- **Time Complexity:** `O(n)` — each node is enqueued and dequeued once.
- **Space Complexity:** `O(w)` — where `w` is the maximum width of the tree (up to `n/2` in a complete binary tree).

### Go Implementation

```go
func (node *TreeNode[T]) LevelOrderTraversal() {
	if node == nil {
		return
	}

	levelorder := []T{}
	queue := Queue[T]{}
	queue.Enqueue(node)

	for len(queue.List) > 0 {
		currentNode := queue.Dequeue()
		levelorder = append(levelorder, currentNode.data)

		if currentNode.left != nil {
			queue.Enqueue(currentNode.left)
		}
		if currentNode.right != nil {
			queue.Enqueue(currentNode.right)
		}
	}

	fmt.Println(levelorder)
}
```
---



## Part 9: Iterative Pre-Order Traversal (DFS — DLR)

Iterative pre-order traversal visits nodes in **Data → Left → Right** order using an explicit stack (`Stack[TreeNode[T]]` or `Stack[*TreeNode[T]]`). Because a stack is LIFO, push the **right** child before the **left** child so the left subtree is popped and processed first.

### Example Tree

```text
           1
         /   \
        2     3
       / \   / \
      4   5 6   7
```

### Step-by-Step Trace

| Step | Action | Stack (bottom → top) | Output So Far |
| :--- | :--- | :--- | :--- |
| 1 | Push root (`1`) | `[1]` | `[]` |
| 2 | Pop `1`, push `3`, push `2` | `[3, 2]` | `[1]` |
| 3 | Pop `2`, push `5`, push `4` | `[3, 5, 4]` | `[1, 2]` |
| 4 | Pop `4` (no children) | `[3, 5]` | `[1, 2, 4]` |
| 5 | Pop `5` (no children) | `[3]` | `[1, 2, 4, 5]` |
| 6 | Pop `3`, push `7`, push `6` | `[7, 6]` | `[1, 2, 4, 5, 3]` |
| 7 | Pop `6` (no children) | `[7]` | `[1, 2, 4, 5, 3, 6]` |
| 8 | Pop `7` (no children) | `[]` | `[1, 2, 4, 5, 3, 6, 7]` |

**Final Output:** `[1 2 4 5 3 6 7]`

### Complexity

- **Time Complexity:** `O(n)` — each node is pushed and popped once.
- **Space Complexity:** `O(h)` — where `h` is the height of the tree (`O(log n)` if balanced, `O(n)` if skewed).

### Go Implementation

```go
func (root *TreeNode[T]) PreOrderTraversal() {
	if root == nil {
		return
	}

	pre_order_iterative := []T{}
	stack := &Stack[TreeNode[T]]{}

	stack.PushItem(*root)

	for len(stack.Items) != 0 {
		top := stack.PeekItem()
		stack.PopItem()
		pre_order_iterative = append(pre_order_iterative, top.data)

		if top.right != nil {
			stack.PushItem(*top.right)
		}
		if top.left != nil {
			stack.PushItem(*top.left)
		}
	}

	fmt.Println(pre_order_iterative)
}
```

## Part 10: Iterative In-Order Traversal (DFS — LDR)

Iterative in-order traversal visits nodes in **Left → Data → Right** order using an explicit stack (`Stack[*TreeNode[T]]`). Dive all the way left from the current node, pop and record, then move to the right subtree.

### Example Tree

```text
           1
         /   \
        2     3
       / \   / \
      4   5 6   7
```

### Step-by-Step Trace

| Step | Action | Stack (bottom → top) | Output So Far |
| :--- | :--- | :--- | :--- |
| 1 | Dive left from `1` → `2` → `4` | `[1, 2, 4]` | `[]` |
| 2 | Pop `4`, no right child | `[1, 2]` | `[4]` |
| 3 | Pop `2`, move to right `5`, dive left (none) | `[1, 5]` | `[4, 2]` |
| 4 | Pop `5`, no right child | `[1]` | `[4, 2, 5]` |
| 5 | Pop `1`, move to right `3`, dive left to `6` | `[3, 6]` | `[4, 2, 5, 1]` |
| 6 | Pop `6`, no right child | `[3]` | `[4, 2, 5, 1, 6]` |
| 7 | Pop `3`, move to right `7`, dive left (none) | `[7]` | `[4, 2, 5, 1, 6, 3]` |
| 8 | Pop `7`, no right child | `[]` | `[4, 2, 5, 1, 6, 3, 7]` |

**Final Output:** `[4 2 5 1 6 3 7]`

### Complexity

- **Time Complexity:** `O(n)` — each node is pushed and popped once.
- **Space Complexity:** `O(h)` — where `h` is the height of the tree (`O(log n)` if balanced, `O(n)` if skewed).

### Go Implementation

```go
func (root *TreeNode[T]) InOrderTraversal() {
	if root == nil {
		return
	}

	var result []T
	stack := Stack[*TreeNode[T]]{}
	curr := root

	for curr != nil || len(stack.Items) > 0 {
		for curr != nil {
			stack.PushItem(curr)
			curr = curr.left
		}

		node, ok := stack.PopItem()
		if !ok {
			break
		}

		result = append(result, node.data)
		curr = node.right
	}

	fmt.Println(result)
}
```

---

## Part 11: Iterative Post-Order Traversal (DFS — LRD)

Iterative post-order traversal visits nodes in **Left → Right → Data** order. Using two stacks (`stack1` and `stack2`), push nodes in `Data → Right → Left` order onto `stack2`, then pop `stack2` to get `Left → Right → Data`.

### Example Tree

```text
           1
         /   \
        2     3
       / \   / \
      4   5 6   7
```

### Step-by-Step Trace

| Step | Action | Stack 1 (Processing) | Stack 2 (Reversed Output) |
| :--- | :--- | :--- | :--- |
| 1 | Push root (`1`) | `[1]` | `[]` |
| 2 | Pop `1` → push `2, 3`; push `1` to Stack 2 | `[2, 3]` | `[1]` |
| 3 | Pop `3` → push `6, 7`; push `3` to Stack 2 | `[2, 6, 7]` | `[1, 3]` |
| 4 | Pop `7`; push `7` to Stack 2 | `[2, 6]` | `[1, 3, 7]` |
| 5 | Pop `6`; push `6` to Stack 2 | `[2]` | `[1, 3, 7, 6]` |
| 6 | Pop `2` → push `4, 5`; push `2` to Stack 2 | `[4, 5]` | `[1, 3, 7, 6, 2]` |
| 7 | Pop `5`; push `5` to Stack 2 | `[4]` | `[1, 3, 7, 6, 2, 5]` |
| 8 | Pop `4`; push `4` to Stack 2 | `[]` | `[1, 3, 7, 6, 2, 5, 4]` |

**Final Output:** `[4 5 2 6 7 3 1]`

### Complexity

- **Time Complexity:** `O(n)` — each node is pushed and popped a constant number of times.
- **Space Complexity:** `O(n)` — both stacks together hold up to `O(n)` nodes.

### Go Implementation

```go
func (root *TreeNode[T]) PostOrderTraversal() {
	if root == nil {
		return
	}

	stack1 := &Stack[*TreeNode[T]]{}
	stack2 := &Stack[*TreeNode[T]]{}

	stack1.PushItem(root)

	for len(stack1.Items) > 0 {
		curr, ok := stack1.PopItem()
		if !ok {
			break
		}
		stack2.PushItem(curr)

		if curr.left != nil {
			stack1.PushItem(curr.left)
		}
		if curr.right != nil {
			stack1.PushItem(curr.right)
		}
	}

	result := make([]T, 0, len(stack2.Items))
	for len(stack2.Items) > 0 {
		curr, ok := stack2.PopItem()
		if !ok {
			break
		}
		result = append(result, curr.data)
	}

	fmt.Println(result)
}
```


## Part 12: Iterative Post-Order Traversal (DFS — LRD)

Iterative post-order traversal visits nodes in **Left → Right → Data** order using a **single stack** (`Stack[*TreeNode[T]]`) and a `lastVisited` pointer—matching the same `curr` / dive-left loop structure as `InOrderTraversal`.

### Example Tree

```text
           1
         /   \
        2     3
       / \   / \
      4   5 6   7
```

### Step-by-Step Trace

| Step | Action | `curr` after step | Stack (bottom → top) | `lastVisited` | `result` |
| :--- | :--- | :--- | :--- | :--- | :--- |
| 1 | Dive left from `1` → `2` → `4` | `nil` | `[1, 2, 4]` | `nil` | `[]` |
| 2 | Peek `4` (no right), pop `4` | `nil` | `[1, 2]` | `4` | `[4]` |
| 3 | Peek `2` (`5` != `lastVisited`), set `curr = 5`, dive left | `nil` | `[1, 2, 5]` | `4` | `[4]` |
| 4 | Peek `5` (no right), pop `5` | `nil` | `[1, 2]` | `5` | `[4, 5]` |
| 5 | Peek `2` (`5` == `lastVisited`), pop `2` | `nil` | `[1]` | `2` | `[4, 5, 2]` |
| 6 | Peek `1` (`3` != `lastVisited`), set `curr = 3`, dive left to `6` | `nil` | `[1, 3, 6]` | `2` | `[4, 5, 2]` |
| 7 | Peek `6` (no right), pop `6` | `nil` | `[1, 3]` | `6` | `[4, 5, 2, 6]` |
| 8 | Peek `3` (`7` != `lastVisited`), set `curr = 7`, dive left | `nil` | `[1, 3, 7]` | `6` | `[4, 5, 2, 6]` |
| 9 | Peek `7` (no right), pop `7` | `nil` | `[1, 3]` | `7` | `[4, 5, 2, 6, 7]` |
| 10 | Peek `3` (`7` == `lastVisited`), pop `3` | `nil` | `[1]` | `3` | `[4, 5, 2, 6, 7, 3]` |
| 11 | Peek `1` (`3` == `lastVisited`), pop `1` | `nil` | `[]` | `1` | `[4, 5, 2, 6, 7, 3, 1]` |

**Final Output:** `[4 5 2 6 7 3 1]`

### Complexity

- **Time Complexity:** `O(n)` — each node is pushed and popped once.
- **Space Complexity:** `O(h)` — stack holds at most one root-to-leaf path (`O(log n)` balanced, `O(n)` skewed).

### Go Implementation

```go
func (root *TreeNode[T]) PostOrderTraversal() {
	if root == nil {
		return
	}

	var result []T
	stack := Stack[*TreeNode[T]]{}
	curr := root
	var lastVisited *TreeNode[T]

	for curr != nil || len(stack.Items) > 0 {
		for curr != nil {
			stack.PushItem(curr)
			curr = curr.left
		}

		top, ok := stack.PeekItem()
		if !ok {
			break
		}

		if top.right != nil && lastVisited != top.right {
			curr = top.right
		} else {
			node, ok := stack.PopItem()
			if !ok {
				break
			}
			result = append(result, node.data)
			lastVisited = node
		}
	}

	fmt.Println(result)
}
```


## Part 13: Pre-Order, In-Order, and Post-Order in One Traversal (DFS)

Collect **Pre-Order (`DLR`)**, **In-Order (`LDR`)**, and **Post-Order (`LRD`)** in a single iterative pass using one explicit `Stack[Pair[T]]`, where each entry tracks `(node, state)`:

- `state == 1`: Record in **Pre-Order**, increment `state` to `2`, re-push `node`, then push `node.left` (`state = 1`).
- `state == 2`: Record in **In-Order**, increment `state` to `3`, re-push `node`, then push `node.right` (`state = 1`).
- `state == 3`: Record in **Post-Order** and do **not** re-push.

### Example Tree

```text
           1
         /   \
        2     3
       / \   / \
      4   5 6   7
```

### Step-by-Step Trace (Key Transitions)

| Popped `(node, state)` | Action | Re-pushed / Pushed | `pre` | `in` | `post` |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `(1, 1)` | `state` `1 → 2` | `(1, 2)`, `(2, 1)` | `[1]` | `[]` | `[]` |
| `(2, 1)` | `state` `1 → 2` | `(2, 2)`, `(4, 1)` | `[1, 2]` | `[]` | `[]` |
| `(4, 1)` | `state` `1 → 2` | `(4, 2)` | `[1, 2, 4]` | `[]` | `[]` |
| `(4, 2)` | `state` `2 → 3` | `(4, 3)` | `[1, 2, 4]` | `[4]` | `[]` |
| `(4, 3)` | Finalize `4` | None | `[1, 2, 4]` | `[4]` | `[4]` |
| `(2, 2)` | `state` `2 → 3` | `(2, 3)`, `(5, 1)` | `[1, 2, 4]` | `[4, 2]` | `[4]` |
| `…` | Continues through `5, 1, 3, 6, 7` | — | `[1 2 4 5 3 6 7]` | `[4 2 5 1 6 3 7]` | `[4 5 2 6 7 3 1]` |

**Final Outputs:**
- **Pre-Order:** `[1 2 4 5 3 6 7]`
- **In-Order:** `[4 2 5 1 6 3 7]`
- **Post-Order:** `[4 5 2 6 7 3 1]`

### Complexity

- **Time Complexity:** `O(n)` — each node enters and leaves the stack a constant number of times (3 states).
- **Space Complexity:** `O(n)` — `O(h)` for the stack (`O(log n)` balanced, `O(n)` skewed), plus `O(n)` for each output slice.

### Go Implementation

```go
type Pair[T any] struct {
	node  *TreeNode[T]
	state int // 1: pre, 2: in, 3: post
}

func (root *TreeNode[T]) PreInPostTraversal() (pre, inOrder, post []T) {
	if root == nil {
		return nil, nil, nil
	}

	stack := Stack[Pair[T]]{}
	stack.PushItem(Pair[T]{node: root, state: 1})

	for len(stack.Items) > 0 {
		it, ok := stack.PopItem()
		if !ok {
			break
		}

		// Pre-order: increment 1 -> 2, push back, push left child.
		if it.state == 1 {
			pre = append(pre, it.node.data)
			it.state++
			stack.PushItem(it)

			if it.node.left != nil {
				stack.PushItem(Pair[T]{node: it.node.left, state: 1})
			}
		} else if it.state == 2 { // In-order: increment 2 -> 3, push back, push right child.
			inOrder = append(inOrder, it.node.data)
			it.state++
			stack.PushItem(it)

			if it.node.right != nil {
				stack.PushItem(Pair[T]{node: it.node.right, state: 1})
			}
		} else { // Post-order: do not push back again.
			post = append(post, it.node.data)
		}
	}

	return pre, inOrder, post
}
```

## Part 14: Maximum Depth (Height) of a Binary Tree

Using the **node-count convention** from your earlier code (`nil` → `0`, single node → `1`), the maximum depth of a binary tree is the number of nodes along the longest path from the root down to a leaf.

### Example Tree (from your `main()`)

```text
           1
         /   \
        2     3
             / \
            4   6
           /
          5

```

### Step-by-Step Trace

| Node | `Left.MaxDepth()` | `Right.MaxDepth()` | `1 + max(lh, rh)` |
| --- | --- | --- | --- |
| `5` | `0` | `0` | `1` |
| `4` | `1` (`5`) | `0` | `2` |
| `6` | `0` | `0` | `1` |
| `3` | `2` (`4`) | `1` (`6`) | `3` |
| `2` | `0` | `0` | `1` |
| `1` (root) | `1` (`2`) | `3` (`3`) | **`4`** |

### Complexity

* **Time Complexity:** `O(n)` — visits each node once.
* **Space Complexity:** `O(h)` — recursion call stack, where `h` is the tree height (`O(log n)` if balanced, `O(n)` if skewed).

### Go Implementation (Your Shared Code)

```go
func (root *TreeNode[T]) MaxDepth() int {
	if root == nil {
		return 0
	}

	lh := root.Left.MaxDepth()
	rh := root.Right.MaxDepth()

	return 1 + max(lh, rh)
}

```

### Convention Note (Edges vs. Nodes)

* **Node count (this implementation):** empty tree = `0`, single node = `1`.
* **Edge count (Part 1–2 notes):** empty tree = `-1`, single node = `0` — in that convention, the result is `MaxDepth() - 1` for non-empty trees.



## Part 15: Check if a Binary Tree is Height-Balanced

A binary tree is **height-balanced** if, for **every** node, the heights of its left and right subtrees differ by at most `1` (using the **node-count convention** from Part 14: `nil` → `0`, single node → `1`).

$$\vert{}h(\text{left}) - h(\text{right})\vert{} \le 1$$

### Example Trees

**Balanced (`true`):**

```text
           3
         /   \
        9     20
             /  \
            15   7

```

At `3`: `lh = 1`, `rh = 2`, `|1 - 2| = 1` (and both subtrees are balanced).

**Unbalanced (`false`):**

```text
           1
         /   \
        3     2
       / \
      5   4
     / \
    7   6

```

At `1`: `lh = 3`, `rh = 1`, `|3 - 1| = 2 > 1`.

---

### Approach 1: Top-Down (Recomputing Height)

Check the height difference at the current node, then recursively check both subtrees. Simple to read, but **fixes the one-sided bug** from your earlier `check_balanced_b_tree()` by checking both `diff < -1 || diff > 1`.

#### Complexity

* **Time Complexity:** $O(n^2)$ worst case (skewed tree recomputes heights repeatedly).
* **Space Complexity:** $O(h)$ recursion stack.

#### Go Implementation

```go
func (root *TreeNode[T]) IsBalancedTopDown() bool {
	if root == nil {
		return true
	}

	lh := root.Left.MaxDepth()
	rh := root.Right.MaxDepth()

	diff := lh - rh
	if diff < -1 || diff > 1 {
		return false
	}

	return root.Left.IsBalancedTopDown() && root.Right.IsBalancedTopDown()
}

```

---

### Approach 2: Bottom-Up (Single Pass — Recommended)

Compute subtree height and balance together in one post-order pass. Return `-1` as a sentinel meaning **"unbalanced"** so failures short-circuit immediately.

#### Step-by-Step Trace (Unbalanced Example)

| Node | Left Height | Right Height | Check / Returned Value |
| --- | --- | --- | --- |
| `7`, `6` | `0`, `0` | `0`, `0` | `1`, `1` |
| `5` | `1` | `1` | `2` |
| `4` | `0` | `0` | `1` |
| `3` | `2` | `1` | `3` |
| `2` | `0` | `0` | `1` |
| `1` (root) | `3` | `1` | `|3 - 1| = 2 > 1` → **`-1` (unbalanced)** |

#### Complexity

* **Time Complexity:** $O(n)$ — each node is visited once.
* **Space Complexity:** $O(h)$ recursion stack (`O(log n)` balanced, `O(n)` skewed).

#### Go Implementation

```go
func (root *TreeNode[T]) IsBalanced() bool {
	return root.checkHeight() != -1
}

func (root *TreeNode[T]) checkHeight() int {
	if root == nil {
		return 0
	}

	lh := root.Left.checkHeight()
	if lh == -1 {
		return -1
	}

	rh := root.Right.checkHeight()
	if rh == -1 {
		return -1
	}

	diff := lh - rh
	if diff < -1 || diff > 1 {
		return -1
	}

	return 1 + max(lh, rh)
}

```

*(Note: Keep your `TreeNode[T]` fields—`Left` and `Right`—consistent with Part 14 so both `MaxDepth()` and `IsBalanced()` compile together.)*