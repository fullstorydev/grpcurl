package main

import (
	"testing"
	"time"
)

func TestTimingDoneEndsOpenSubSpans(t *testing.T) {
	// A failing dial exits while its Dial and BlockingDial spans are still
	// open. Finishing the root must give those spans a real duration.
	root := &timingData{Title: "Timing Data", Start: time.Now()}
	dial := root.Child("Dial")
	blocking := dial.Child("BlockingDial")
	time.Sleep(time.Millisecond)

	root.Done()

	for _, td := range []*timingData{root, dial, blocking} {
		if td.Value == 0 {
			t.Errorf("%s: span left with zero duration", td.Title)
		}
	}
	if blocking.Value > root.Value {
		t.Errorf("BlockingDial %s outlasts root %s", blocking.Value, root.Value)
	}
}

func TestTimingDoneKeepsFinishedSpans(t *testing.T) {
	root := &timingData{Title: "Timing Data", Start: time.Now()}
	done := root.Child("Done")
	time.Sleep(time.Millisecond)
	done.Done()
	want := done.Value
	time.Sleep(time.Millisecond)

	root.Done()

	if done.Value != want {
		t.Errorf("finished span changed from %s to %s", want, done.Value)
	}
}
