/*
 *  Copyright (c) 2024-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package syncing

import "testing"

func TestUnit_Switch(t *testing.T) {
	sync := NewSwitch()

	if sync.IsOn() {
		t.Fatal("new switch is on")
	}
	if !sync.IsOff() {
		t.Fatal("new switch is not off")
	}

	if !sync.On() {
		t.Fatal("first On should change the switch")
	}
	if sync.On() {
		t.Fatal("second On should leave the switch unchanged")
	}

	if sync.IsOff() || !sync.IsOn() {
		t.Fatal("switch state after On is incorrect")
	}
	if !sync.Off() {
		t.Fatal("Off should change the switch")
	}
	if sync.Off() {
		t.Fatal("second Off should leave the switch unchanged")
	}
}
