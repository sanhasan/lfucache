package linkedlist

import "iter"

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
	All() iter.Seq[V]
	Insert(curElement, nextElement Element[V])
	PushFront(curElement Element[V])
	PushBack(curElement Element[V])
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

func (l *linkList[V]) All() iter.Seq[V] {
	return func(yield func(V) bool) {
		for elem := l.Front(); elem != l.Back().Next(); elem = elem.Next() {
			if !yield(elem.Value()) {
				return
			}
		}
	}
}

func (l *linkList[V]) Insert(curElement, nextElement Element[V]) {
	changeNeighbors(nextElement.(*element[V]).prev, curElement.(*element[V]))
	changeNeighbors(curElement.(*element[V]), nextElement.(*element[V]))
	l.size++
}

func (l *linkList[V]) PushFront(curElement Element[V]) {
	l.Insert(curElement, l.Front())
}

// Не используется в реализации кеша, но для единообразия добавил,
// ну и логично иметь такой метод в листе (в отдельности от кеша)
func (l *linkList[V]) PushBack(curElement Element[V]) {
	l.Insert(curElement, l.Back().Next())
}

func (l *linkList[V]) Erase(delElement Element[V]) {
	e := delElement.(*element[V])
	changeNeighbors(e.prev, e.next)

	e.prev = nil
	e.next = nil
	l.size--
}

func (l *linkList[V]) PopFront() {
	l.Erase(l.Front())
}

func (l *linkList[V]) PopBack() {
	l.Erase(l.Back())
}
