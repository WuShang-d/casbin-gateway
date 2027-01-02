// Copyright 2026 The casbin Authors. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"fmt"
	"os"
	"path/filepath"

	"fyne.io/systray"
)

var startInTrayFlag bool

func lightweightMarkerPath() string {
	return filepath.Join(gatewayHome(), "data", "desktop-lightweight")
}

func lightweightEnabled() bool {
	_, err := os.Stat(lightweightMarkerPath())
	return err == nil
}

func setLightweight(enabled bool) error {
	marker := lightweightMarkerPath()
	if !enabled {
		if err := os.Remove(marker); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(marker), 0o700); err != nil {
		return err
	}
	return os.WriteFile(marker, []byte("1\n"), 0o600)
}

func toggleLightweight(item *systray.MenuItem) {
	want := !lightweightEnabled()
	if err := setLightweight(want); err != nil {
		fmt.Fprintln(os.Stderr, "casbin-gateway-desktop:", err)
		return
	}
	if want {
		item.Check()
	} else {
		item.Uncheck()
	}
}

func shouldOpenWindowOnStart() bool {
	if handedOver.taken {
		return handedOver.window
	}
	return !startInTrayFlag && !lightweightEnabled()
}
