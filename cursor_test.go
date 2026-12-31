package main

import (
	"testing"
	"time"
)

func TestIntegerDates(t *testing.T) {
	epoch := time.Unix(0, 0).UTC()
	for _, test := range []struct {
		data      []byte
		unit      TimeSinceEpochUnit
		unsigned  bool
		bigEndian bool
		want      time.Time
	}{
		{[]byte{0xff}, DaysSinceEpoch, false, false, epoch.AddDate(0, 0, -1)},
		{[]byte{0xff, 0xfe}, MilliSecondsSinceEpoch, false, true, epoch.Add(-2 * time.Millisecond)},
		{[]byte{0xff, 0xff, 0xff, 0xff}, SecondsSinceEpoch, false, false, epoch.Add(-time.Second)},
		{[]byte{0xff, 0xff, 0xff, 0xff}, SecondsSinceEpoch, true, false, time.Unix(4294967295, 0)},
	} {
		c := Cursor{mode: IntegerMode, int_length: len(test.data), epoch_time: epoch,
			epoch_unit: test.unit, unsigned: test.unsigned, big_endian: test.bigEndian}
		if got := c.interpretBytesAsTime(test.data); !got.Equal(test.want) {
			t.Errorf("%x unsigned=%t: got %v, want %v", test.data, test.unsigned, got, test.want)
		}
	}
}

func TestDaysSinceCustomEpoch(t *testing.T) {
	c := Cursor{mode: IntegerMode, int_length: 4, epoch_unit: DaysSinceEpoch,
		epoch_time: time.Date(1601, 1, 1, 0, 0, 0, 0, time.UTC)}
	// There are 134774 days between the Windows and Unix epochs.
	got := c.interpretBytesAsTime([]byte{0x76, 0x0e, 0x02, 0x00})
	if !got.Equal(time.Unix(0, 0)) {
		t.Errorf("got %v, want the Unix epoch", got)
	}
}
