package mysql

import (
	"strconv"
	"testing"
)

func TestHighSQLModeBits(t *testing.T) {
	mode, err := GetSQLMode("NO_ENGINE_SUBSTITUTION,PAD_CHAR_TO_FULL_LENGTH")
	if err != nil {
		t.Fatal(err)
	}
	if int64(mode) != 1<<31|1<<32 {
		t.Errorf("unexpected mode bits: %b", mode)
	}
}

func TestLargeDefaultLengths(t *testing.T) {
	want := int64(4294967295)
	if strconv.IntSize == 32 {
		want = -1
	}
	for _, tp := range []byte{TypeLongBlob, TypeJSON} {
		flen, decimal := GetDefaultFieldLengthAndDecimal(tp)
		if int64(flen) != want || decimal != 0 {
			t.Errorf("type %d: got (%d, %d), want (%d, 0)", tp, flen, decimal, want)
		}
	}
}
