package pdf

import (
	"bytes"
	"testing"
	"time"

	"github.com/tdewolff/test"
)

func TestCreationDateOption(t *testing.T) {
	render := func() []byte {
		var buf bytes.Buffer
		opts := DefaultOptions
		opts.CreationDate = time.Date(2000, 1, 2, 3, 4, 5, 0, time.UTC)
		p := New(&buf, 10, 10, &opts)
		test.Error(t, p.Close())
		return buf.Bytes()
	}
	a := render()
	time.Sleep(1100 * time.Millisecond) // across a second boundary
	b := render()
	test.T(t, bytes.Contains(a, []byte("D:20000102030405Z")), true, "fixed creation date")
	test.T(t, bytes.Equal(a, b), true, "byte-identical with a fixed date")
}
