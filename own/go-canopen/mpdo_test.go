// SPDX-License-Identifier: MIT

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/otfabric/go-canopen/eds"
)

// TestWriteEventsEveryWrite: mpdo-receive reports every write, also two
// writes of one object in a row with no time between them, and no write
// below 0x2000 or after stop.
func TestWriteEventsEveryWrite(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	path := filepath.Join(filepath.Dir(file), "..", "..", "fixtures", "eds", "mpdo-device.eds")
	if _, err := os.Stat(path); err != nil {
		t.Skip("fixtures/ not found (built outside the repository)")
	}
	f, err := eds.ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}
	d, err := f.Dictionary(10)
	if err != nil {
		t.Fatal(err)
	}
	out := make(chan map[string]any, 8)
	stop := writeEvents(d, 10, out)
	for _, w := range []struct {
		index uint16
		data  []byte
	}{{0x2001, []byte{0xEF, 0xBE}}, {0x2001, []byte{0x12, 0x34}}, {0x1017, []byte{0x64, 0x00}}} {
		if err := d.Write(w.index, 0, w.data); err != nil {
			t.Fatalf("write 0x%04X: %v", w.index, err)
		}
	}
	stop()
	if err := d.Write(0x2001, 0, []byte{0x56, 0x78}); err != nil {
		t.Fatal(err)
	}
	close(out)
	var got []string
	for e := range out {
		if e["type"] != "mpdo" || e["node"] != 10 || e["subindex"] != 0 {
			t.Errorf("event %v", e)
		}
		got = append(got, e["index"].(string)+"="+e["data"].(string))
	}
	if want := []string{"0x2001=efbe", "0x2001=1234"}; len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("events %v, want %v", got, want)
	}
}
