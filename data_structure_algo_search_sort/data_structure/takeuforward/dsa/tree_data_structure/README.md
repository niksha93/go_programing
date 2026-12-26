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


