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

package webservice

import (
	"sync/atomic"

	"github.com/apache/yunikorn-core/pkg/locking"
)

var idGen atomic.Uint64

// StreamingLimiter tracks the concurrent streaming connections.
type StreamingLimiter struct {
	perHostStreams map[string]uint64 // number of connections per host
	streams        uint64            // number of connections (total)
	id             string            // unique name for configmap callback

	maxStreams        uint64 // maximum number of event streams
	maxPerHostStreams uint64 // maximum number of event streams per host

	locking.Mutex
}

func NewStreamingLimiter() *StreamingLimiter { _ = "STUB: not implemented"; return nil }

func (sl *StreamingLimiter) AddHost(host string) bool { _ = "STUB: not implemented"; return false }

func (sl *StreamingLimiter) RemoveHost(host string) { _ = "STUB: not implemented"; return }

func (sl *StreamingLimiter) setLimits() { _ = "STUB: not implemented"; return }
