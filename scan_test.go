package main

import "testing"

func TestUnsigned64Input(t *testing.T) {
	for _, bigEndian := range []bool{false, true} {
		cursor := Cursor{mode: IntegerMode, int_length: 8, unsigned: true, big_endian: bigEndian}
		for _, tc := range []struct {
			input string
			want  uint64
		}{
			{"9223372036854775808", 1 << 63},
			{"18446744073709551615", 1<<64 - 1},
		} {
			data, rest := scanEditedContent(tc.input, cursor)
			if rest != "" || data != binaryStringForInteger64(tc.want, bigEndian) {
				t.Errorf("edit %s (big endian %t): got %x and remainder %q", tc.input, bigEndian, data, rest)
			}
			buf := []byte("x" + binaryStringForInteger64(tc.want, bigEndian))
			got := scanSearchString(tc.input, buf, cursor, nil, make(chan int, 10))
			if got == nil || got.pos != 1 || got.mode != IntegerMode || !got.unsigned || got.int_length != 8 {
				t.Errorf("search %s (big endian %t): got %+v", tc.input, bigEndian, got)
			}
		}
		if _, rest := scanEditedContent("18446744073709551616", cursor); rest == "" {
			t.Error("accepted an integer larger than uint64")
		}
	}
}

func TestSearchAcrossCursor(t *testing.T) {
	for _, tc := range []struct {
		data string
		pos  int
		want int
	}{
		{"abc", 2, 0},
		{"xabc", 2, 1},
		{"abcabc", 1, 3},
		{"abc", 0, -1},
		{"bcxa", 3, -1},
		{"ab", 1, -1},
	} {
		got := scanSearchString("abc", []byte(tc.data), Cursor{pos: tc.pos, mode: StringMode}, nil, make(chan int, 2))
		pos := -1
		if got != nil {
			pos = got.pos
		}
		if pos != tc.want {
			t.Errorf("search in %q from %d got %d want %d", tc.data, tc.pos, pos, tc.want)
		}
	}
}

func TestOffsetExpressions(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  int
	}{
		{"2 * 4", 8},
		{"+2 * 4", 18},
		{"+ (2 + 4) / 2", 13},
		{"-3", 7},
		{"+2 *", -1},
		{"1/0", -1},
		{"+8 / (2 - 2)", -1},
		{"8/2", 4},
	} {
		if got := scanOffset(tc.input, 10); got != tc.want {
			t.Errorf("scanOffset(%q, 10) = %d, want %d", tc.input, got, tc.want)
		}
	}
}
