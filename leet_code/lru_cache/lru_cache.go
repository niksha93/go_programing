package lru_cache

type node struct {
	key        int
	value      int
	prev, next *node
}

type LRUCache struct {
	capacity   int
	cache      map[int]*node
	head, tail *node // head.next = MRU, tail.prev = LRU
}

func Constructor(capacity int) LRUCache {
	head := &node{}
	tail := &node{}
	head.next = tail
	tail.prev = head

	return LRUCache{
		capacity: capacity,
		cache:    make(map[int]*node, capacity),
		head:     head,
		tail:     tail,
	}
}

func (this *LRUCache) Get(key int) int {
	n, ok := this.cache[key]
	if !ok {
		return -1
	}
	this.moveToFront(n)
	return n.value
}

func (this *LRUCache) Put(key int, value int) {
	if n, ok := this.cache[key]; ok {
		n.value = value
		this.moveToFront(n)
		return
	}

	if len(this.cache) == this.capacity {
		lru := this.tail.prev
		this.removeNode(lru)
		delete(this.cache, lru.key)
	}

	n := &node{key: key, value: value}
	this.cache[key] = n
	this.addToFront(n)
}

func (this *LRUCache) addToFront(n *node) {
	n.prev = this.head
	n.next = this.head.next
	this.head.next.prev = n
	this.head.next = n
}

func (this *LRUCache) removeNode(n *node) {
	n.prev.next = n.next
	n.next.prev = n.prev
	n.prev = nil
	n.next = nil
}

func (this *LRUCache) moveToFront(n *node) {
	this.removeNode(n)
	this.addToFront(n)
}
