package burrow

import (
	"testing"
)

func TestMain(t *testing.T) {
	b := New(t.TempDir())
	err := b.Explore()
	if err != nil {
		t.Log(err)
	}
}
