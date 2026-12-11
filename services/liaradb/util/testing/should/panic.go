package should

type T interface {
	Error(args ...any)
	Helper()
}

func Panic(t T, m string, p func()) {
	t.Helper()

	defer assertPanic(t, m)

	p()
}

func assertPanic(t T, m string) {
	t.Helper()

	if r := recover(); r == nil {
		t.Error(m)
	}
}
