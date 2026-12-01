package queue

import (
	"container/list"
	"iter"
)

type MapQueue[K comparable, V Value] struct {
	hash          map[K]*hashItem
	list          list.List
	dirty         list.List
	flushing      list.List
	flushingCount int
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
	return mq.list.Len() + mq.dirty.Len() + mq.flushingCount
}

func (mq *MapQueue[K, V]) Push(k K, v V) {
	if mq.hash == nil {
		mq.hash = make(map[K]*hashItem)
	}
	var i hashItem
	if v.Dirty() {
		i.dirty = mq.dirty.PushBack(mapTuple[K, V]{k, v})
	} else {
		i.clean = mq.list.PushBack(mapTuple[K, V]{k, v})
	}
	mq.hash[k] = &i
}

func (mq *MapQueue[K, V]) Pop() (V, bool) {
	f := mq.list.Front()
	if f == nil {
		return mq.popDirty()
	}

	t, ok := mq.list.Remove(f).(mapTuple[K, V])
	if ok {
		delete(mq.hash, t.key)
	}
	return t.value, ok
}

func (mq *MapQueue[K, V]) popDirty() (V, bool) {
	f := mq.dirty.Front()
	if f == nil {
		return mq.zero()
	}

	t, ok := mq.dirty.Remove(f).(mapTuple[K, V])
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

	if e.Dirty() {
		t, ok := mq.dirty.Remove(e.dirty).(mapTuple[K, V])
		if ok {
			delete(mq.hash, t.key)
		}
		return t.value, ok
	} else {
		t, ok := mq.list.Remove(e.clean).(mapTuple[K, V])
		if ok {
			delete(mq.hash, t.key)
		}
		return t.value, ok
	}
}

func (mq *MapQueue[K, V]) zero() (V, bool) {
	var v V
	return v, false
}

func (mq *MapQueue[K, V]) MoveToFlushing() {
	mq.flushing.PushBackList(&mq.dirty)
	mq.flushingCount += mq.flushing.Len()
	mq.dirty.Init()
}

func (mq *MapQueue[K, V]) MoveToClean() {
	mq.list.PushBackList(&mq.flushing)
	mq.flushing.Init()
	mq.flushingCount = 0
}

func (mq *MapQueue[K, V]) MoveToDirty() {
	mq.dirty.PushBackList(&mq.flushing)
	mq.flushing.Init()
	mq.flushingCount = 0
}

func (mq *MapQueue[K, V]) IterateDirty() iter.Seq[V] {
	return func(yield func(V) bool) {
		e := mq.flushing.Front()
		for {
			if e == nil || !yield(e.Value.(mapTuple[K, V]).value) {
				return
			}
			e = e.Next()
		}
	}
}
