package lfucache

import (
	"errors"
	"iter"

	"github.com/igoroutine-courses/gonature.lfucache/internal/linkedlist"
)

var ErrKeyNotFound = errors.New("key not found")

const DefaultCapacity = 5

type Cache[K comparable, V any] interface {
	Get(key K) (V, error)
	Put(key K, value V)
	All() iter.Seq2[K, V]
	Size() int
	Capacity() int
	GetKeyFrequency(key K) (int, error)
}

type cacheImpl[K comparable, V any] struct {
	list      linkedlist.List[*counterBlock[K, V]]
	elemByKey map[K]*pointersToLists[K, V]
	capacity  int
}

type pointersToLists[K comparable, V any] struct {
	globalPos linkedlist.Element[*counterBlock[K, V]]
	localPos  linkedlist.Element[*cachePair[K, V]]
}

type counterBlock[K comparable, V any] struct {
	counter int
	list    linkedlist.List[*cachePair[K, V]]
}

func (cb *counterBlock[K, V]) Len() int {
	return cb.list.Len()
}

type cachePair[K comparable, V any] struct {
	key   K
	value V
}

func New[K comparable, V any](caps ...int) *cacheImpl[K, V] {
	capacity := DefaultCapacity
	if len(caps) > 0 {
		if caps[0] < 0 {
			panic("capacity must be positive")
		}
		capacity = caps[0]
	}
	return &cacheImpl[K, V]{
		list:      linkedlist.NewList[*counterBlock[K, V]](),
		elemByKey: make(map[K]*pointersToLists[K, V], capacity),
		capacity:  capacity,
	}
}

func (c *cacheImpl[K, V]) Get(key K) (V, error) {
	if pointers, ok := c.elemByKey[key]; ok {
		value := pointers.localPos.Value()
		c.incrementCounter(pointers, value)
		return value.value, nil
	}
	var zero V
	return zero, ErrKeyNotFound
}

func (c *cacheImpl[K, V]) Put(key K, value V) {
	if pointers, ok := c.elemByKey[key]; ok {
		pair := pointers.localPos.Value()
		pair.value = value
		c.incrementCounter(pointers, pair)
		return
	}

	var ptl *pointersToLists[K, V]
	if c.Size() == c.Capacity() {
		ptl = c.removeLastElement()
	} else {
		ptl = &pointersToLists[K, V]{}
	}

	if c.Size() == 0 || c.list.Back().Value().counter != 1 {
		c.buildNewCacheBlock(1, c.list.Back().Next())
	}

	if ptl.localPos == nil {
		newElem := linkedlist.NewElement[*cachePair[K, V]](&cachePair[K, V]{key: key, value: value})
		ptl.localPos = newElem
	} else {
		existing := ptl.localPos.Value()
		existing.key = key
		existing.value = value
	}

	ptl.globalPos = c.list.Back()
	c.list.Back().Value().list.PushFront(ptl.localPos)
	c.list.ChangeSize(1)
	c.elemByKey[key] = ptl
}

func (c *cacheImpl[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for block := c.list.Front(); block != c.list.Back().Next(); block = block.Next() {
			blockVal := block.Value()
			for entry := blockVal.list.Front(); entry != blockVal.list.Back().Next(); entry = entry.Next() {
				entryVal := entry.Value()
				if !yield(entryVal.key, entryVal.value) {
					return
				}
			}
		}
	}
}

func (c *cacheImpl[K, V]) Size() int {
	return c.list.Len()
}

func (c *cacheImpl[K, V]) Capacity() int {
	return c.capacity
}

func (c *cacheImpl[K, V]) GetKeyFrequency(key K) (int, error) {
	if pointers, ok := c.elemByKey[key]; ok {
		cnt := pointers.globalPos.Value().counter
		return cnt, nil
	}
	return 0, ErrKeyNotFound
}

func (c *cacheImpl[K, V]) removeLastElement() *pointersToLists[K, V] {
	lastElem := c.list.Back().Value().list.Back().Value()
	oldMemory := c.elemByKey[lastElem.key]
	delete(c.elemByKey, lastElem.key)
	c.list.Back().Value().list.Erase(c.list.Back().Value().list.Back())
	c.list.ChangeSize(-1)

	if c.list.Back().Value().list.Len() == 0 {
		oldBlock := c.list.Back()
		c.list.Erase(c.list.Back())
		oldBlockData := oldBlock.Value()
		oldBlockData.counter = 0
		c.list.PushFront(oldBlock)
	}
	return oldMemory
}

func (c *cacheImpl[K, V]) incrementCounter(ptl *pointersToLists[K, V], pair *cachePair[K, V]) {
	ptl.globalPos.Value().list.Erase(ptl.localPos)

	if ptl.globalPos.Prev().Value() == nil || ptl.globalPos.Prev().Value().counter != ptl.globalPos.Value().counter+1 {
		c.buildNewCacheBlock(ptl.globalPos.Value().counter+1, ptl.globalPos)
	}

	ptl.globalPos = ptl.globalPos.Prev()
	ptl.localPos.SetValue(pair)
	ptl.globalPos.Value().list.PushFront(ptl.localPos)

	if ptl.globalPos.Next().Value().list.Len() == 0 {
		c.list.Erase(ptl.globalPos.Next())
	}

	c.elemByKey[pair.key] = ptl
}

func (c *cacheImpl[K, V]) buildNewCacheBlock(cnt int, nextElement linkedlist.Element[*counterBlock[K, V]]) {
	if c.Size() != 0 && c.list.Front().Value().counter == 0 {
		oldMemory := c.list.Front()
		c.list.PopFront()
		oldMemoryVal := oldMemory.Value()
		oldMemoryVal.counter = 1
		c.list.Insert(oldMemory, nextElement)
	} else {
		newElem := linkedlist.NewElement[*counterBlock[K, V]](&counterBlock[K, V]{
			counter: cnt,
			list:    linkedlist.NewList[*cachePair[K, V]](),
		})
		c.list.Insert(newElem, nextElement)
	}
}
