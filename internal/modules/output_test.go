package modules

import (
	"os"
	"strings"
	"sync"
	"testing"
)

func TestOversizedOutputIsDrained(t *testing.T) {
	manager, err := New(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	record := &record{manifest: Manifest{ID: "output"}, state: State{Logs: []Log{}}}
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	var readers sync.WaitGroup
	readers.Add(1)
	go manager.readOutput(record, &process{}, reader, false, &readers)
	written := make(chan struct{})
	go func() {
		defer close(written)
		defer writer.Close()
		_, _ = writer.WriteString(strings.Repeat("x", 5*1024*1024) + "\n")
		_, _ = writer.WriteString("next line\n")
	}()
	waitFor(t, func() bool {
		select {
		case <-written:
			return true
		default:
			return false
		}
	})
	readers.Wait()
	if len(record.state.Logs) != 3 || record.state.Logs[2].Message != "next line" {
		t.Fatalf("output was not drained: %d log entries", len(record.state.Logs))
	}
}
