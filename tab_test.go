package main

import (
	"testing"

	"github.com/nsf/termbox-go"
)

func TestTogglePreviousModeAtEnd(t *testing.T) {
	tab := NewDataTab(FileInfo{bytes: make([]byte, 999)})
	for _, key := range "itGt" {
		tab.handleKeyEvent(termbox.Event{Ch: key}, nil)
	}
	if tab.cursor.mode != StringMode || tab.cursor.pos != 998 {
		t.Fatalf("mode %d at %d would read %d bytes", tab.cursor.mode, tab.cursor.pos, tab.cursor.length())
	}

	tab.handleKeyEvent(termbox.Event{Ch: 'g'}, nil)
	tab.handleKeyEvent(termbox.Event{Ch: 't'}, nil)
	if tab.cursor.mode != IntegerMode {
		t.Fatal("expected to restore integer mode where it fits")
	}
}

func TestIntegerEditRange(t *testing.T) {
	for _, tc := range []struct {
		width          int
		unsigned       bool
		limit, outside string
	}{
		{1, true, "255", "256"},
		{1, true, "0", "-1"},
		{1, false, "-128", "-129"},
		{1, false, "127", "128"},
		{2, true, "65535", "65536"},
		{2, false, "-32768", "-32769"},
		{4, true, "4294967295", "4294967296"},
		{4, false, "2147483647", "2147483648"},
		{8, true, "18446744073709551615", "18446744073709551616"},
		{8, false, "-9223372036854775808", "-9223372036854775809"},
	} {
		for _, bigEndian := range []bool{false, true} {
			tab := DataTab{
				cursor:       Cursor{mode: IntegerMode, int_length: tc.width, unsigned: tc.unsigned, big_endian: bigEndian},
				field_editor: &FieldEditor{},
				bytes:        make([]byte, tc.width),
			}
			tab.updateEditedContent(tc.limit)
			if !tab.field_editor.valid || tab.editContent() != tc.limit {
				t.Errorf("failed to store %s", tc.limit)
			}
			tab.updateEditedContent(tc.outside)
			if tab.field_editor.valid || tab.editContent() != tc.limit {
				t.Errorf("editing %s to %s left %s", tc.limit, tc.outside, tab.editContent())
			}
		}
	}
}
