package evidence

import "testing"

func TestExtractCopyright(t *testing.T) {
	for _, c := range []struct {
		s, w string
		ok   bool
	}{{"Copyright (c) Isaac Z. Schlueter and Contributors\n", "Copyright (c) Isaac Z. Schlueter and Contributors", true}, {"Copyright A\n\nCopyright B\n\nCopyright B", "Copyright A*", true}, {"Copyright notice X", "", false}} {
		w, ok := ExtractCopyright(c.s)
		if w != c.w || ok != c.ok {
			t.Fatal(w, ok)
		}
	}
}
