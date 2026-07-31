package linkedlist

import "iter"

type Element[V any] struct {
	prev, next *Element[V]
	Value      V
}

func NewElement[V any](value V) *Element[V] {
	elem := &Element[V]{Value: value}
	elem.prev = elem
	elem.next = elem
	return elem
}

func (e *Element[V]) Prev() *Element[V] {
	return e.prev
}

func (e *Element[V]) Next() *Element[V] {
	return e.next
}

func (e *Element[V]) setPrev(pr *Element[V]) {
	e.prev = pr
}

func (e *Element[V]) setNext(nx *Element[V]) {
	e.next = nx
}

func changeNeighbors[V any](left, right *Element[V]) {
	left.setNext(right)
	right.setPrev(left)
}

type List[V any] interface {
	Len() int
	Front() *Element[V]
	Back() *Element[V]
	All() iter.Seq[V]
	Insert(curElement, nextElement *Element[V])
	PushFront(curElement *Element[V])
	PushBack(curElement *Element[V])
	Erase(delElement *Element[V])
	PopFront()
	PopBack()
}

type linkList[V any] struct {
	root Element[V]
	size int
}

func NewList[V any]() List[V] {
	l := new(linkList[V])
	l.root.setPrev(&l.root)
	l.root.setNext(&l.root)
	return l
}

func (l *linkList[V]) Len() int {
	return l.size
}

func (l *linkList[V]) Front() *Element[V] {
	return l.root.next
}

func (l *linkList[V]) Back() *Element[V] {
	return l.root.prev
}

func (l *linkList[V]) All() iter.Seq[V] {
	return func(yield func(V) bool) {
		for elem := l.Front(); elem != &l.root; elem = elem.Next() {
			if !yield(elem.Value) {
				return
			}
		}
	}
}

func (l *linkList[V]) Insert(curElement, nextElement *Element[V]) {
	changeNeighbors(nextElement.prev, curElement)
	changeNeighbors(curElement, nextElement)
	l.size++
}

func (l *linkList[V]) PushFront(curElement *Element[V]) {
	l.Insert(curElement, l.Front())
}

// Не используется в реализации кеша, но для единообразия добавил,
// ну и логично иметь такой метод в листе (в отдельности от кеша)
func (l *linkList[V]) PushBack(curElement *Element[V]) {
	l.Insert(curElement, l.Back().Next())
}

func (l *linkList[V]) Erase(delElement *Element[V]) {
	changeNeighbors(delElement.prev, delElement.next)

	delElement.prev = nil
	delElement.next = nil
	l.size--
}

func (l *linkList[V]) PopFront() {
	l.Erase(l.Front())
}

func (l *linkList[V]) PopBack() {
	l.Erase(l.Back())
}
