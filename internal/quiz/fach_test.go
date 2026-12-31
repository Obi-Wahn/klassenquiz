package quiz

import (
	"testing"
)

func TestKlassen(t *testing.T) {
	if k := KlasseSaeubern(" 7a ,, 7A, 8  b,"); k != "7a, 8 b" {
		t.Error(k)
	}
}
