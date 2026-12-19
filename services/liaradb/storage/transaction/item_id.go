package transaction

import "fmt"

type ItemID struct {
	store string
	value string
}

func newItemID(store string, value string) ItemID {
	return ItemID{
		store: store,
		value: value,
	}
}

func (i ItemID) String() string {
	return fmt.Sprintf("%v|%v", i.store, i.value)
}
