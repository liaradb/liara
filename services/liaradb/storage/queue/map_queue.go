package queue

import (
	"container/list"
	"iter"
)

type MapQueue[K comparable, V Value] struct {
	list  list.List
	dirty list.List
	hash  map[K]hashItem
}

type mapTuple[K comparable, V Value] struct {
	key   K
	value V
}

type hashItem struct {
	clean *list.Element
	dirty *list.Element
}

func (i hashItem) Dirty() bool { return i.dirty != nil }

type Value interface {
	Dirty() bool
}

func (mq *MapQueue[K, V]) Count() int {
	return mq.list.Len() + mq.dirty.Len()
}

func (mq *MapQueue[K, V]) Push(k K, v V) {
	if mq.hash == nil {
		mq.hash = make(map[K]hashItem)
	}
	var i hashItem
	i.clean = mq.list.PushBack(mapTuple[K, V]{k, v})
	mq.hash[k] = i
}

func (mq *MapQueue[K, V]) Pop() (V, bool) {
	f := mq.list.Front()
	if f == nil {
		return mq.zero()
	}

	t, ok := mq.list.Remove(f).(mapTuple[K, V])
	if ok {
		delete(mq.hash, t.key)
	}
	return t.value, ok
}

func (mq *MapQueue[K, V]) Remove(k K) (V, bool) {
	e, ok := mq.hash[k]
	if !ok {
		return mq.zero()
	}

	t, ok := mq.list.Remove(e.clean).(mapTuple[K, V])
	if ok {
		delete(mq.hash, t.key)
	}
	return t.value, ok
}

func (mq *MapQueue[K, V]) zero() (V, bool) {
	var v V
	return v, false
}

func (mq MapQueue[K, V]) Iterate() iter.Seq[V] {
	return func(yield func(V) bool) {
		e := mq.list.Front()
		for {
			if e == nil || !yield(e.Value.(mapTuple[K, V]).value) {
				return
			}
			e = e.Next()
		}
	}
}
