package queue

import (
	"container/list"
)

type MapQueue[K comparable, V Value] struct {
	hash  map[K]*hashItem
	list  list.List
	dirty list.List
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
	Clean()
}

func (mq *MapQueue[K, V]) Count() int {
	return mq.list.Len() + mq.dirty.Len()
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

func (mq *MapQueue[K, V]) RemoveDirty(k K) (V, bool) {
	e, ok := mq.hash[k]
	if !ok || !e.Dirty() {
		return mq.zero()
	}

	t, ok := mq.dirty.Remove(e.dirty).(mapTuple[K, V])
	if ok {
		delete(mq.hash, t.key)
	}
	return t.value, ok
}

func (mq *MapQueue[K, V]) zero() (V, bool) {
	var v V
	return v, false
}

func (mq *MapQueue[K, V]) MoveToFlushing[U any](p func(V) U) []U {
	items := make([]U, 0, mq.dirty.Len())
	for e := mq.dirty.Front(); e != nil; e = e.Next() {
		mt := e.Value.(mapTuple[K, V])
		items = append(items, p(mt.value))

		mt.value.Clean()
		hi := mq.hash[mt.key]
		hi.dirty = nil
		hi.clean = mq.list.PushBack(mt)
	}
	mq.dirty.Init()
	return items
}

func (mq *MapQueue[K, V]) DirtyKeys() []K {
	keys := make([]K, 0, mq.dirty.Len())
	for e := mq.dirty.Front(); e != nil; e = e.Next() {
		mt := e.Value.(mapTuple[K, V])
		keys = append(keys, mt.key)
	}
	return keys
}
