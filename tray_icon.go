package main

import _ "embed"

// The approved T/hexagon mark uses a single colour at tray sizes.
//go:embed assets/branding/production/tray-light.png
var trayLightIcon []byte

//go:embed assets/branding/production/tray-dark.png
var trayDarkIcon []byte

func trayIcon() []byte     { return trayLightIcon }
func trayIconDark() []byte { return trayDarkIcon }
