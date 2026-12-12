package main

import (
	"changeme/internal/modules"
	state "changeme/internal/overlay"
	"encoding/json"
	"errors"
	"math"
	"sort"
	"time"
)

func (o *OverlayService) GetView(id string) (modules.ViewInfo, error) {
	return o.core.GetOverlayView(id)
}
func (o *OverlayService) Call(id, method string, args map[string]any) (any, error) {
	if _, err := o.core.OverlayManifest(id); err != nil {
		return nil, err
	}
	str := func(key string) string { s, _ := args[key].(string); return s }
	switch method {
	case "emitFx":
		return nil, o.EmitFx(id, args["payload"])
	case "getSetting":
		return o.core.GetOverlaySetting(id, str("key"))
	case "setSetting":
		return nil, o.core.SetOverlaySetting(id, str("key"), args["value"])
	case "runAction":
		return nil, o.core.RunOverlayAction(id, str("actionId"), args["payload"])
	case "saveTextFile":
		options, err := textFileOptions(args["options"])
		if err != nil {
			return nil, err
		}
		return o.core.SaveOverlayText(id, str("dirPath"), str("filename"), str("content"), options)
	case "listTextFiles":
		return o.core.ListOverlayTextFiles(id)
	case "readTextFile":
		return o.core.ReadOverlayTextFile(id, str("filename"))
	case "deleteTextFile":
		options, err := textFileOptions(args["options"])
		if err != nil {
			return nil, err
		}
		return nil, o.core.DeleteOverlayTextFile(id, str("filename"), options.ExpectedUpdatedAt)
	case "notify":
		var options modules.Notification
		if raw, ok := args["options"]; ok {
			data, err := json.Marshal(raw)
			if err != nil {
				return nil, err
			}
			if err = json.Unmarshal(data, &options); err != nil {
				return nil, err
			}
		}
		return o.deliver(id, str("key"), str("title"), str("message"), str("_surface"), options)
	case "scheduleNotification":
		if len(str("title")) > 256 || len(str("message")) > 4096 {
			return nil, errors.New("notification too long")
		}
		deadline, _ := args["deadline"].(float64)
		if math.IsNaN(deadline) || math.IsInf(deadline, 0) || deadline < float64(time.Now().UnixMilli())-60000 || deadline > float64(time.Now().Add(7*24*time.Hour).UnixMilli()) {
			return nil, errors.New("invalid notification deadline")
		}
		alarm := state.Alarm{Surface: str("_surface"), ModuleID: id, Key: str("key"), Deadline: int64(deadline), Title: str("title"), Message: str("message")}
		if alarm.Key == "" || len(alarm.Key) > 100 {
			return nil, errors.New("invalid alarm key")
		}
		key := id + ":" + alarm.Key
		if err := o.store.Update(func(s *state.State) error { s.Alarms[key] = alarm; return nil }); err != nil {
			return nil, err
		}
		o.arm(alarm)
		return nil, nil
	case "cancelNotification":
		key := id + ":" + str("key")
		o.mu.Lock()
		if timer := o.timers[key]; timer != nil {
			timer.Stop()
			delete(o.timers, key)
		}
		o.mu.Unlock()
		return nil, o.store.Update(func(s *state.State) error { delete(s.Alarms, key); return nil })
	}
	return nil, errors.New("unknown overlay method")
}
func textFileOptions(value any) (modules.TextSaveOptions, error) {
	var result modules.TextSaveOptions
	if value == nil {
		return result, nil
	}
	options, ok := value.(map[string]any)
	if !ok {
		return result, errors.New("invalid text file options")
	}
	if raw, exists := options["overwrite"]; exists {
		var valid bool
		result.Overwrite, valid = raw.(bool)
		if !valid {
			return result, errors.New("overwrite must be boolean")
		}
	}
	if raw, exists := options["expectedUpdatedAt"]; exists {
		stamp, valid := raw.(string)
		if !valid || len(stamp) > 64 {
			return result, errors.New("invalid expectedUpdatedAt")
		}
		result.ExpectedUpdatedAt = &stamp
	}
	return result, nil
}
func (o *OverlayService) arm(alarm state.Alarm) {
	key := alarm.ModuleID + ":" + alarm.Key
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.closed {
		return
	}
	if timer := o.timers[key]; timer != nil {
		timer.Stop()
	}
	o.timers[key] = time.AfterFunc(max(0, time.Until(time.UnixMilli(alarm.Deadline))), func() { _, _ = o.deliver(alarm.ModuleID, alarm.Key, alarm.Title, alarm.Message, alarm.Surface) })
}
func (o *OverlayService) deliver(id, key, title, body, surface string, options ...modules.Notification) (bool, error) {
	// Alarms persisted by older hosts used the old presentation names.
	if surface == "workspace" {
		surface = "hub"
	}
	if surface == "pinned" {
		surface = "overlay"
	}
	if len(title) > 256 || len(body) > 4096 {
		return false, errors.New("notification too long")
	}
	o.mu.Lock()
	closed := o.closed
	o.mu.Unlock()
	if closed {
		return false, nil
	}
	if _, err := o.core.OverlayManifest(id); err != nil {
		return false, err
	}
	delivered := true
	full := id + ":" + key
	if err := o.store.Update(func(s *state.State) error {
		if key != "" {
			if _, ok := s.Delivered[full]; ok {
				delivered = false
				return nil
			}
			s.Delivered[full] = time.Now().UnixMilli()
			delete(s.Alarms, full)
			if len(s.Delivered) > 128 {
				keys := []string{}
				for k := range s.Delivered {
					keys = append(keys, k)
				}
				sort.Slice(keys, func(i, j int) bool { return s.Delivered[keys[i]] < s.Delivered[keys[j]] })
				delete(s.Delivered, keys[0])
			}
		}
		return nil
	}); err != nil {
		return false, err
	}
	if !delivered {
		return false, nil
	}
	if key != "" {
		o.mu.Lock()
		if timer := o.timers[full]; timer != nil {
			timer.Stop()
			delete(o.timers, full)
		}
		o.mu.Unlock()
	}
	_ = o.core.NotifyOverlay(id, title, body, options...)
	if o.app != nil {
		o.app.Event.Emit("overlay:message", map[string]any{"moduleId": id, "type": "notification", "soundMode": "native", "key": key, "title": title, "message": body})
	}
	return true, nil
}
