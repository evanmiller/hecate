package main

import "testing"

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
