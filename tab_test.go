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
