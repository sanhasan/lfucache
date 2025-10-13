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

// В кеше храню двусвязный список списков, где внутренние списки отвечают за
// конкретное количество запросов к элементам кеша (в каждом из них
// хранятся элементы, к которым количество обращений было counter)
// Также хранится map c указателями на позиции в обоих типах списков
type cacheImpl[K comparable, V any] struct {
	list      linkedlist.List[*counterBlock[K, V]]
	elemByKey map[K]*pointersToLists[K, V]
	capacity  int
	size      int
}

// Указатели на лист количеств, в котором находится элемент,
// и внутри листа количеств
type pointersToLists[K comparable, V any] struct {
	globalPos linkedlist.Element[*counterBlock[K, V]]
	localPos  linkedlist.Element[*cachePair[K, V]]
}

// структура листа количеств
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
		size:      0,
	}
}

func (c *cacheImpl[K, V]) Get(key K) (V, error) {
	if pointers, ok := c.elemByKey[key]; ok {
		pair := pointers.localPos.Value()
		c.incrementCounter(pointers, pair)
		return pair.value, nil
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
	// если элемента нет, то его счётчик обращений будет равен 1

	// В случае вытеснения переиспользуем память для нового элемента
	var ptl *pointersToLists[K, V]
	if c.Size() == c.Capacity() {
		ptl = c.removeLastElement()
	} else {
		// в этом случае создаём новый элемент, поля nil
		ptl = &pointersToLists[K, V]{}
	}

	// если нет нужного блока - создадим
	if c.Size() == 0 || c.list.Back().Value().counter != 1 {
		c.buildNewCacheBlock(1, c.list.Back().Next())
	}

	if ptl.localPos == nil {
		newElem := linkedlist.NewElement[*cachePair[K, V]](&cachePair[K, V]{key: key, value: value})
		ptl.localPos = newElem
	} else {
		// старая память - можно перезаписать
		existing := ptl.localPos.Value()
		existing.key = key
		existing.value = value
	}

	// блок с счётчиком 1 - последний
	ptl.globalPos = c.list.Back()
	// добавляем как самый новый из тех, в которые тыкнулись 1 раз
	c.list.Back().Value().list.PushFront(ptl.localPos)
	c.size++
	c.elemByKey[key] = ptl
}

func (c *cacheImpl[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		// list.Back().Next() == list.root
		for block := c.list.Front(); block != c.list.Back().Next(); block = block.Next() {
			blockVal := block.Value()
			for pair := blockVal.list.Front(); pair != blockVal.list.Back().Next(); pair = pair.Next() {
				entryVal := pair.Value()
				if !yield(entryVal.key, entryVal.value) {
					return
				}
			}
		}
	}
}

func (c *cacheImpl[K, V]) Size() int {
	return c.size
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

// Удаляем элемент, к которому меньше всего обращений, а из них тот,
// кого добавили позже всех.
// Вызывается только при вытеснении (c.Size() == c.Capacity())
func (c *cacheImpl[K, V]) removeLastElement() *pointersToLists[K, V] {
	// При положительном капасити c.list.Back() и
	// Back() для внутреннего листа отличны от list.root
	lastElem := c.list.Back().Value().list.Back().Value()
	// Можем переиспользовать эту память, передав её для создания нового элемента
	oldMemory := c.elemByKey[lastElem.key]
	delete(c.elemByKey, lastElem.key)
	c.list.Back().Value().list.PopBack()
	// c.list.Back().Value().list.Erase(c.list.Back().Value().list.Back())
	// l := c.list.Back().Value().list
	// l.Erase(l.Back())
	c.size--

	if c.list.Back().Value().list.Len() == 0 {
		// Если после удаления блок стал пустым, то его тоже нужно удалить.
		// Но вместо удаления давайте переподвяжем его, как правого от корня,
		// в таком случае, когда понадобится блок мы сможем им воспользоваться
		// и не аллоцировать новую память.
		// Это будет корректно, ведь и у этого блока counter 0, и у root-а тоже 0,
		// а значит при операциях с блоками большими, чем текущий max counter,
		// вся логика сохранится
		oldBlock := c.list.Back()
		// c.list.Erase(c.list.Back())
		c.list.PopBack()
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
