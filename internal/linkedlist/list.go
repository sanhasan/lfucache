package linkedlist

type Element[V any] interface {
	Prev() Element[V]
	Next() Element[V]
	Value() V
	SetValue(val V)
}
type element[V any] struct {
	prev, next *element[V]
	value      V
}

func NewElement[V any](value V) Element[V] {
	elem := &element[V]{value: value}
	elem.prev = elem
	elem.next = elem
	return elem
}

func (e *element[V]) Prev() Element[V] {
	return e.prev
}

func (e *element[V]) Next() Element[V] {
	return e.next
}

func (e *element[V]) Value() V {
	return e.value
}

func (e *element[V]) SetValue(val V) {
	e.value = val
}

func changeNeighbors[V any](left, right *element[V]) {
	left.next = right
	right.prev = left
}

type List[V any] interface {
	Len() int
	Front() Element[V]
	Back() Element[V]
	Insert(tmpElement, nextElement Element[V])
	PushFront(tmpElement Element[V])
	Erase(delElement Element[V])
	PopFront()
	PopBack()
}

type linkList[V any] struct {
	root element[V]
	size int
}

func NewList[V any]() List[V] {
	l := new(linkList[V])
	l.root.prev = &l.root
	l.root.next = &l.root
	return l
}

func (l *linkList[V]) Len() int {
	return l.size
}

func (l *linkList[V]) Front() Element[V] {
	return l.root.next
}

func (l *linkList[V]) Back() Element[V] {
	return l.root.prev
}

func (l *linkList[V]) Insert(tmpElement, nextElement Element[V]) {
	changeNeighbors(nextElement.(*element[V]).prev, tmpElement.(*element[V]))
	changeNeighbors(tmpElement.(*element[V]), nextElement.(*element[V]))
	if _, ok := any(l.root.Value()).(interface{ Len() int }); !ok {
		l.size++
	}
}

func (l *linkList[V]) PushFront(tmpElement Element[V]) {
	l.Insert(tmpElement, l.Front())
}

func (l *linkList[V]) Erase(delElement Element[V]) {
	e := delElement.(*element[V])
	changeNeighbors(e.prev, e.next)

	e.prev = nil
	e.next = nil
	if _, ok := any(l.root.Value()).(interface{ Len() int }); !ok {
		l.size--
	}
}

func (l *linkList[V]) PopFront() {
	l.Erase(l.Front())
}

func (l *linkList[V]) PopBack() {
	l.Erase(l.Back())
}
