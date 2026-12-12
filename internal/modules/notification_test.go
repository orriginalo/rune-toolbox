package modules

import "testing"

func TestNotificationIPCIdentitySilentAndProgress(t *testing.T) {
	var events []Event
	m, err := New(t.TempDir(), func(event Event) { events = append(events, event) })
	if err != nil {
		t.Fatal(err)
	}
	r := &record{manifest: Manifest{ID: "backup", Name: "Rune Backup", Icon: "archive"}, state: State{Logs: []Log{}}}
	m.consume(r, &process{}, `@@HUB:{"type":"progress","id":"job","percent":64,"message":"Archiving","silent":true}`, false)
	e := events[len(events)-1]
	if e.Kind != "progress" || e.ModuleName != "Rune Backup" || e.ModuleIcon != "archive" || e.Notification.ID != "job" || !e.Notification.Silent || *e.Notification.Progress != 64 {
		t.Fatal(e)
	}
	m.consume(r, &process{}, `@@HUB:{"type":"notify","id":"job","level":"success","title":"Done","silent":true,"sound":"success"}`, false)
	e = events[len(events)-1]
	if e.Kind != "notify" || e.Notification.Level != "success" || !e.Notification.Silent || e.Notification.Sound != "success" || len(r.state.Logs) != 0 {
		t.Fatal(e, r.state.Logs)
	}
}
