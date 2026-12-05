/*
 *  Copyright (c) 2024-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package syncing

import (
	"errors"
	"testing"
)

func TestLockCallbacks(t *testing.T) {
	lock := NewLock()
	called := false
	lock.Lock(func() { called = true })
	if !called {
		t.Fatal("Lock callback was not called")
	}
	called = false
	lock.RLock(func() { called = true })
	if !called {
		t.Fatal("RLock callback was not called")
	}

	panicValue := errors.New("callback panic")
	func() {
		defer func() {
			if got := recover(); got != panicValue {
				t.Fatalf("panic = %v, want %v", got, panicValue)
			}
		}()
		lock.Lock(func() { panic(panicValue) })
	}()
	lock.Lock(func() {}) // the mutex must be released during panic unwinding
}

func TestXLockCallbacks(t *testing.T) {
	xlock := NewXLock[int]()
	wantErr := errors.New("callback error")

	if got, err := xlock.Lock(func() (int, error) { return 7, wantErr }); got != 7 || !errors.Is(err, wantErr) {
		t.Fatalf("Lock() = %d, %v; want 7, %v", got, err, wantErr)
	}
	if got, err := xlock.RLock(func() (int, error) { return 9, nil }); got != 9 || err != nil {
		t.Fatalf("RLock() = %d, %v; want 9, nil", got, err)
	}

	panicValue := errors.New("callback panic")
	func() {
		defer func() {
			if got := recover(); got != panicValue {
				t.Fatalf("panic = %v, want %v", got, panicValue)
			}
		}()
		_, _ = xlock.RLock(func() (int, error) { panic(panicValue) })
	}()
	if got, err := xlock.Lock(func() (int, error) { return 11, nil }); got != 11 || err != nil {
		t.Fatalf("Lock() after panic = %d, %v; want 11, nil", got, err)
	}
}
