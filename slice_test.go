/*
 *  Copyright (c) 2024-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package syncing

import (
	"slices"
	"testing"
)

func TestSliceBasicOperations(t *testing.T) {
	s := NewSlice[int](4)
	if got := s.Size(); got != 0 {
		t.Fatalf("initial size = %d, want 0", got)
	}

	s.Append(1, 2)
	s.Push(3)
	if got := s.Size(); got != 3 {
		t.Fatalf("size after Append and Push = %d, want 3", got)
	}
	if got, ok := s.Pop(); !ok || got != 3 {
		t.Fatalf("Pop() = %d, %t; want 3, true", got, ok)
	}
	if got, ok := s.Pop(); !ok || got != 2 {
		t.Fatalf("Pop() = %d, %t; want 2, true", got, ok)
	}

	copyOfData := s.All()
	if !slices.Equal(copyOfData, []int{1}) {
		t.Fatalf("All() = %v, want [1]", copyOfData)
	}
	copyOfData[0] = 100
	if got, ok := s.Index(0); !ok || got != 1 {
		t.Fatalf("Index(0) after changing All() copy = %d, %t; want 1, true", got, ok)
	}
	if _, ok := s.Index(-1); ok {
		t.Fatal("Index(-1) succeeded")
	}
	if _, ok := s.Index(1); ok {
		t.Fatal("Index(len) succeeded")
	}

	s.Reset()
	if got := s.Size(); got != 0 {
		t.Fatalf("size after Reset = %d, want 0", got)
	}
	if got, ok := s.Pop(); ok || got != 0 {
		t.Fatalf("Pop() on an empty slice = %d, %t; want 0, false", got, ok)
	}
	if got := s.All(); len(got) != 0 {
		t.Fatalf("All() on an empty slice = %v, want empty", got)
	}
	if got := s.Extract(); len(got) != 0 {
		t.Fatalf("Extract() on an empty slice = %v, want empty", got)
	}
	s.Append(4)
	if got := s.Extract(); !slices.Equal(got, []int{4}) || s.Size() != 0 {
		t.Fatalf("Extract() = %v, size after Extract = %d; want [4], 0", got, s.Size())
	}
}

func TestSliceSplice(t *testing.T) {
	tests := []struct {
		name        string
		initial     []int
		start       int
		deleteCount int
		elements    []int
		want        []int
	}{
		{"replace", []int{1, 2, 3, 4}, 1, 2, []int{8, 9}, []int{1, 8, 9, 4}},
		{"insert at start", []int{1, 2}, 0, 0, []int{8}, []int{8, 1, 2}},
		{"insert at end", []int{1, 2}, 2, 0, []int{8}, []int{1, 2, 8}},
		{"delete past end", []int{1, 2, 3}, 1, 20, nil, []int{1}},
		{"negative start", []int{1, 2, 3}, -2, 1, []int{8}, []int{8, 2, 3}},
		{"start past end", []int{1, 2, 3}, 8, 0, []int{8}, []int{1, 2, 3, 8}},
		{"negative delete count", []int{1, 2, 3}, 1, -3, nil, []int{1, 2, 3}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewSlice[int](0)
			s.Append(tt.initial...)
			s.Splice(tt.start, tt.deleteCount, tt.elements...)
			if got := s.All(); !slices.Equal(got, tt.want) {
				t.Fatalf("Splice() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSliceSetChecked(t *testing.T) {
	// Extend within existing capacity and verify that the gap is zeroed.
	s := NewSlice[int](5)
	s.Append(7)
	if !s.SetChecked(3, 9) {
		t.Fatal("SetChecked within capacity failed")
	}
	if got, want := s.All(), []int{7, 0, 0, 9}; !slices.Equal(got, want) {
		t.Fatalf("SetChecked within capacity = %v, want %v", got, want)
	}
	if !s.SetChecked(1, 8) {
		t.Fatal("SetChecked overwrite failed")
	}
	if got, want := s.All(), []int{7, 8, 0, 9}; !slices.Equal(got, want) {
		t.Fatalf("SetChecked overwrite = %v, want %v", got, want)
	}

	// Extend beyond capacity, then exercise the convenience wrapper.
	if !s.SetChecked(5, 11) {
		t.Fatal("SetChecked allocation failed")
	}
	s.Set(6, 12)
	if got, want := s.All(), []int{7, 8, 0, 9, 0, 11, 12}; !slices.Equal(got, want) {
		t.Fatalf("Set after allocation = %v, want %v", got, want)
	}

	if s.SetChecked(-1, 13) {
		t.Fatal("SetChecked accepted a negative index")
	}
	s.Set(-1, 13)
	if got := s.Size(); got != 7 {
		t.Fatalf("negative Set changed size to %d, want 7", got)
	}

	zeroSized := NewSlice[struct{}](0)
	if zeroSized.SetChecked(maxSliceSetElements, struct{}{}) {
		t.Fatal("SetChecked accepted an index at the element limit")
	}
	large := NewSlice[[128]byte](0)
	if large.SetChecked(maxSliceSetBytes/128, [128]byte{}) {
		t.Fatal("SetChecked accepted an index at the byte limit")
	}
}

func TestSliceYield(t *testing.T) {
	s := NewSlice[int](0)
	s.Append(1, 2, 3)
	var got []int
	for value := range s.Yield() {
		got = append(got, value)
	}
	if !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("Yield() = %v, want [1 2 3]", got)
	}

	count := 0
	for range s.Yield() {
		count++
		break
	}
	if count != 1 {
		t.Fatalf("Yield() after break produced %d values, want 1", count)
	}

	// Yield snapshots the initial length; subsequent Index calls safely skip
	// positions removed after the iterator was created.
	seq := s.Yield()
	count = 0
	seq(func(int) bool {
		count++
		s.Reset()
		return true
	})
	if count != 1 {
		t.Fatalf("Yield() after Reset invoked callback %d times, want 1", count)
	}
}
