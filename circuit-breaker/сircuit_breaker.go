/*
 *  Copyright (c) 2024-2026 Mikhail Knyazhev <markus621@yandex.com>. All rights reserved.
 *  Use of this source code is governed by a BSD 3-Clause license that can be found in the LICENSE file.
 */

package circuitbreaker

import (
	"context"
	"errors"
	"sync"
	"time"

	"go.osspkg.com/syncing"
)

var (
	ErrCircuitOpen       = errors.New("circuit breaker: is open")
	ErrLimitParallelCall = errors.New("circuit breaker: limit parallel call")
)

const (
	stateClosed   int32 = 0
	stateHalfOpen int32 = 1
	stateOpen     int32 = 2
)

type CircuitBreaker struct {
	stateMux      sync.Mutex
	state         int32
	failureCount  int32
	threshold     int32
	timeout       time.Duration
	lastFailure   time.Time
	halfOpenToken int32 // 0 - blocked, 1 - can run 1 call
	parallel      syncing.Control
}

type Config struct {
	MaxParallel uint64
	Threshold   int32
	Timeout     time.Duration
}

func New(c Config) *CircuitBreaker {
	return &CircuitBreaker{
		state:     stateClosed,
		threshold: max(c.Threshold, 1),
		timeout:   max(c.Timeout, time.Millisecond),
		parallel:  syncing.NewControl(max(c.MaxParallel, 1)),
	}
}

func (cb *CircuitBreaker) Execute(
	ctx context.Context,
	call func(ctx context.Context) error,
) error {
	ctx, cancel := context.WithTimeout(ctx, cb.timeout)
	defer cancel()

	if !cb.parallel.Acquire(ctx) {
		if err := ctx.Err(); err != nil {
			return err
		}
		return ErrLimitParallelCall
	}
	defer cb.parallel.Release()

	halfOpen, err := cb.beginCall()
	if err != nil {
		return err
	}

	callErr := func() error {
		defer func() {
			if recovered := recover(); recovered != nil {
				cb.finishCall(halfOpen, false)
				panic(recovered)
			}
		}()

		return call(ctx)
	}()

	cb.finishCall(halfOpen, callErr == nil)
	return callErr
}

func (cb *CircuitBreaker) beginCall() (halfOpen bool, err error) {
	cb.stateMux.Lock()
	defer cb.stateMux.Unlock()

	if cb.state == stateOpen {
		if time.Since(cb.lastFailure) < cb.timeout {
			return false, ErrCircuitOpen
		}

		cb.state = stateHalfOpen
		cb.halfOpenToken = 1
	}

	if cb.state == stateHalfOpen {
		if cb.halfOpenToken != 1 {
			return false, ErrCircuitOpen
		}
		cb.halfOpenToken = 0
		return true, nil
	}

	return false, nil
}

func (cb *CircuitBreaker) finishCall(halfOpen, success bool) {
	cb.stateMux.Lock()
	defer cb.stateMux.Unlock()

	if halfOpen {
		cb.halfOpenToken = 0
		if success {
			cb.failureCount = 0
			cb.state = stateClosed
			return
		}

		cb.lastFailure = time.Now()
		cb.state = stateOpen
		return
	}

	if cb.state != stateClosed {
		return
	}

	if success {
		cb.failureCount = 0
		return
	}

	if cb.failureCount < cb.threshold {
		cb.failureCount++
	}
	if cb.failureCount >= cb.threshold {
		cb.lastFailure = time.Now()
		cb.state = stateOpen
	}
}
