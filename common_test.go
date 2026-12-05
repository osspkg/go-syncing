/*
 *  Copyright (c) 2024-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package syncing

import "testing"

func TestMinMax(t *testing.T) {
	tests := []struct {
		name            string
		value, min, max int
		want            int
	}{
		{"below minimum", -1, 0, 5, 0},
		{"above maximum", 6, 0, 5, 5},
		{"within range", 3, 0, 5, 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := minMax(tt.value, tt.min, tt.max); got != tt.want {
				t.Fatalf("minMax(%d, %d, %d) = %d, want %d", tt.value, tt.min, tt.max, got, tt.want)
			}
		})
	}
}
