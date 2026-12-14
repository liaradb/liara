package storagetesting

import "testing"

func TestStorage(t *testing.T) {
	t.Run("should test", Sync(1, 16, func(t *testing.T, s Storage) {
		if s.Storage == nil {
			t.Fatal("storage must exist")
		}
	}))
}
