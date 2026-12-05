/*
 *  Copyright (c) 2024-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package syncing

import (
	"iter"
	"reflect"
	"sync"
)

type Slice[V any] struct {
	data []V
	mux  sync.RWMutex
}

func NewSlice[V any](size uint) *Slice[V] {
	return &Slice[V]{
		data: make([]V, 0, size),
		mux:  sync.RWMutex{},
	}
}

func (v *Slice[V]) Size() int {
	v.mux.RLock()
	defer v.mux.RUnlock()

	return len(v.data)
}

func (v *Slice[V]) Reset() {
	v.mux.Lock()
	defer v.mux.Unlock()

	v.data = v.data[:0]
}

func (v *Slice[V]) Append(val ...V) {
	v.mux.Lock()
	defer v.mux.Unlock()

	v.data = append(v.data, val...)
}

func (v *Slice[V]) Push(val V) {
	v.mux.Lock()
	defer v.mux.Unlock()

	v.data = append(v.data, val)
}

func (v *Slice[V]) Pop() (el V, ok bool) {
	v.mux.Lock()
	defer v.mux.Unlock()

	n := len(v.data)
	if n == 0 {
		return
	}

	el = v.data[n-1]
	v.data = v.data[:n-1]
	ok = true

	return
}

func (v *Slice[V]) Extract() []V {
	v.mux.Lock()
	defer v.mux.Unlock()

	tmp := make([]V, len(v.data))
	copy(tmp[:], v.data[:])
	v.data = v.data[:0]
	return tmp
}

func (v *Slice[V]) All() []V {
	v.mux.RLock()
	defer v.mux.RUnlock()

	tmp := make([]V, len(v.data))
	copy(tmp[:], v.data[:])
	return tmp
}

func (v *Slice[V]) Splice(start, deleteCount int, elements ...V) {
	v.mux.Lock()
	defer v.mux.Unlock()

	lastPos := len(v.data)
	start = minMax(start, 0, lastPos)
	deleteCount = minMax(deleteCount, 0, lastPos)
	deletePos := minMax(deleteCount+start, 0, lastPos)

	v.data = append(v.data[:start], v.data[deletePos:]...)
	lastPos = len(v.data)

	v.data = append(v.data, elements...)
	copy(v.data[start+len(elements):], v.data[start:lastPos])
	copy(v.data[start:], elements[:])
}

func (v *Slice[V]) Index(i int) (V, bool) {
	v.mux.RLock()
	defer v.mux.RUnlock()

	if i < 0 || i >= len(v.data) {
		var empty V
		return empty, false
	}

	return v.data[i], true
}

const (
	maxSliceSetElements = 1 << 20
	maxSliceSetBytes    = 64 << 20
)

func (v *Slice[V]) Set(i int, val V) {
	_ = v.SetChecked(i, val)
}

func (v *Slice[V]) SetChecked(i int, val V) bool {
	v.mux.Lock()
	defer v.mux.Unlock()

	if i < 0 {
		return false
	}

	if i < len(v.data) {
		v.data[i] = val
		return true
	}

	maxLength := uintptr(maxSliceSetElements)
	elementSize := reflect.TypeFor[V]().Size()
	if elementSize > 0 {
		maxByBytes := uintptr(maxSliceSetBytes) / elementSize
		if maxByBytes < maxLength {
			maxLength = maxByBytes
		}
	}
	if uintptr(i) >= maxLength {
		return false
	}

	needed := i + 1
	oldLength := len(v.data)
	if needed > cap(v.data) {
		data := make([]V, needed)
		copy(data, v.data)
		v.data = data
	} else {
		v.data = v.data[:needed]
		clear(v.data[oldLength:])
	}
	v.data[i] = val
	return true
}

func (v *Slice[V]) Yield() iter.Seq[V] {
	v.mux.RLock()
	length := len(v.data)
	v.mux.RUnlock()

	return func(yield func(V) bool) {
		for i := 0; i < length; i++ {
			if val, ok := v.Index(i); ok {
				if !yield(val) {
					return
				}
			}
		}
	}
}
