/*
 Licensed to the Apache Software Foundation (ASF) under one
 or more contributor license agreements.  See the NOTICE file
 distributed with this work for additional information
 regarding copyright ownership.  The ASF licenses this file
 to you under the Apache License, Version 2.0 (the
 "License"); you may not use this file except in compliance
 with the License.  You may obtain a copy of the License at

     http://www.apache.org/licenses/LICENSE-2.0

 Unless required by applicable law or agreed to in writing, software
 distributed under the License is distributed on an "AS IS" BASIS,
 WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 See the License for the specific language governing permissions and
 limitations under the License.
*/

package locking

import (
	"sync"
	"sync/atomic"

	godeadlock "github.com/sasha-s/go-deadlock"
)

const (
	EnvDeadlockDetectionEnabled = "DEADLOCK_DETECTION_ENABLED"
	EnvDeadlockTimeoutSeconds   = "DEADLOCK_TIMEOUT_SECONDS"
	EnvExitOnDeadlock           = "DEADLOCK_EXIT"
	EnvDisableLockOrder         = "DEADLOCK_DISABLE_LOCK_ORDER"
)

var (
	once               sync.Once
	trackingEnabled    atomic.Bool
	timeoutSeconds     atomic.Int32
	deadlockDetected   atomic.Bool
	testingMode        atomic.Bool
	exitOnDeadlock     atomic.Bool
	disableOrderDetect atomic.Bool
)

type errorBuf struct {
	data string
	sync.Mutex
}

func (b *errorBuf) Write(p []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

func init() {
	once.Do(reInit)
}

func reInit() { _ = "STUB: not implemented"; return }

// set deadlock detection options

// We want to ensure that we write this before any other subsystem is initialized, including logging which may also use locks.
// no way to handle errors just ignore

func onPotentialDeadlock() { _ = "STUB: not implemented"; return }

func printBufContents() { _ = "STUB: not implemented"; return }

func IsTrackingEnabled() bool { _ = "STUB: not implemented"; return false }

func GetDeadlockTimeoutSeconds() int { _ = "STUB: not implemented"; return 0 }

func IsDeadlockDetected() bool { _ = "STUB: not implemented"; return false }

type Mutex struct {
	godeadlock.Mutex
}

type RWMutex struct {
	godeadlock.RWMutex
}
