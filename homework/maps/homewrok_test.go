package main

import (
	"cmp"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

// go test -v homework_test.go

type node[K cmp.Ordered, V any] struct {
	key   K
	value V
	left  *node[K, V]
	right *node[K, V]
}

type OrderedMap[K cmp.Ordered, V any] struct {
	root *node[K, V]
	size int
}

func NewOrderedMap[K cmp.Ordered, V any]() OrderedMap[K, V] {
	return OrderedMap[K, V]{
		root: nil,
		size: 0,
	}
}

func (m *OrderedMap[K, V]) Insert(key K, value V) {
	cur := &m.root
	for *cur != nil {
		n := *cur
		switch {
		case key < n.key:
			cur = &n.left
		case key > n.key:
			cur = &n.right
		default:
			n.value = value
			return
		}
	}
	*cur = newNode(key, value)
	m.size++
}

func (m *OrderedMap[K, V]) Erase(key K) {
	cur := &m.root
	for *cur != nil {
		n := *cur
		switch {
		case key < n.key:
			cur = &n.left
		case key > n.key:
			cur = &n.right
		default:
			removeNode(cur)
			m.size--
			return
		}
	}
}

func removeNode[K cmp.Ordered, V any](cur **node[K, V]) {
	n := *cur
	switch {
	case n.left == nil:
		*cur = n.right
	case n.right == nil:
		*cur = n.left
	default:
		succ := &n.right
		for (*succ).left != nil {
			succ = &(*succ).left
		}
		s := *succ
		n.key, n.value = s.key, s.value
		*succ = s.right
	}
}

func (m *OrderedMap[K, V]) Contains(key K) bool {
	cur := m.root
	for cur != nil {
		switch {
		case key < cur.key:
			cur = cur.left
		case key > cur.key:
			cur = cur.right
		default:
			return true
		}
	}
	return false
}

func (m *OrderedMap[K, V]) Size() int {
	return m.size
}

func (m *OrderedMap[K, V]) ForEach(action func(K, V)) {
	var walk func(*node[K, V])
	walk = func(n *node[K, V]) {
		if n == nil {
			return
		}
		walk(n.left)
		action(n.key, n.value)
		walk(n.right)
	}
	walk(m.root)
}

func newNode[K cmp.Ordered, V any](key K, value V) *node[K, V] {
	return &node[K, V]{
		key:   key,
		value: value,
		left:  nil,
		right: nil,
	}
}

func TestCircularQueue(t *testing.T) {
	data := NewOrderedMap[int, int]()
	assert.Zero(t, data.Size())

	data.Insert(10, 10)
	data.Insert(5, 5)
	data.Insert(15, 15)
	data.Insert(2, 2)
	data.Insert(4, 4)
	data.Insert(12, 12)
	data.Insert(14, 14)

	assert.Equal(t, 7, data.Size())
	assert.True(t, data.Contains(4))
	assert.True(t, data.Contains(12))
	assert.False(t, data.Contains(3))
	assert.False(t, data.Contains(13))

	var keys []int
	expectedKeys := []int{2, 4, 5, 10, 12, 14, 15}
	data.ForEach(func(key, _ int) {
		keys = append(keys, key)
	})

	assert.True(t, reflect.DeepEqual(expectedKeys, keys))

	data.Erase(15)
	data.Erase(14)
	data.Erase(2)

	assert.Equal(t, 4, data.Size())
	assert.True(t, data.Contains(4))
	assert.True(t, data.Contains(12))
	assert.False(t, data.Contains(2))
	assert.False(t, data.Contains(14))

	keys = nil
	expectedKeys = []int{4, 5, 10, 12}
	data.ForEach(func(key, _ int) {
		keys = append(keys, key)
	})

	assert.True(t, reflect.DeepEqual(expectedKeys, keys))
}
