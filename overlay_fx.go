package main

import (
	"changeme/internal/modules"
	"errors"
	"time"
)

var errNoFX = errors.New("module has no overlay.fx")
var errFXClosed = errors.New("overlay is shutting down")

func (o *OverlayService) GetFXView(id string) (modules.ViewInfo, error) { return o.core.GetFXView(id) }
func (o *OverlayService) EmitFx(id string, payload any) error {
	m, err := o.core.OverlayManifest(id)
	if err != nil {
		return err
	}
	if m.Overlay.FX == "" {
		return errNoFX
	}
	return o.enqueueFX(id, payload)
}
func (o *OverlayService) enqueueFX(id string, payload any) error {
	o.mu.Lock()
	closed := o.closed
	o.mu.Unlock()
	if closed {
		return errFXClosed
	}
	if err := o.fx.Push(id, payload, time.Now()); err != nil {
		return err
	}
	o.wakeFX()
	return nil
}
func (o *OverlayService) AckFx(id string, token, through uint64) {
	o.fx.Ack(id, token, through)
	o.wakeFX()
}
func (o *OverlayService) FinishFx(id string, token, through uint64) {
	if o.fx.Done(id, token, through) {
		o.wakeFX()
	}
}
func (o *OverlayService) wakeFX() {
	select {
	case o.fxWake <- struct{}{}:
	default:
	}
}
func (o *OverlayService) runFX() {
	timer := time.NewTimer(time.Hour)
	timer.Stop()
	defer timer.Stop()
	var expiry <-chan time.Time
	for {
		select {
		case <-o.fxStop:
			return
		case <-o.fxWake:
		case <-expiry:
			o.fx.Expire(time.Now())
		}
		if o.app != nil {
			if o.main != nil && !o.main.IsVisible() {
				o.fitMonitor()
			}
			o.broadcast()
			o.applyWindow()
		}
		if next := o.fx.NextDeadline(); next.IsZero() {
			timer.Stop()
			expiry = nil
		} else {
			timer.Reset(max(0, time.Until(next)))
			expiry = timer.C
		}
	}
}
