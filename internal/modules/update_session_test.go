package modules

import (
	"reflect"
	"testing"
)

func TestUpdateSessionPreservesRunningServicesAndRefusesActions(t *testing.T) {
	m, err := New(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	m.records["b"] = &record{manifest: Manifest{Name: "B"}, service: &process{}}
	m.records["a"] = &record{manifest: Manifest{Name: "A"}, service: &process{}}
	m.records["stopped"] = &record{manifest: Manifest{Name: "Stopped"}}
	running, err := m.UpdateSession()
	if err != nil || !reflect.DeepEqual(running, []string{"a", "b"}) {
		t.Fatal(running, err)
	}
	m.records["stopped"].action = &process{}
	if _, err = m.UpdateSession(); err == nil {
		t.Fatal("update can interrupt an action")
	}
}
