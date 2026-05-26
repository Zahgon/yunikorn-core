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

package objects

import (
	"github.com/apache/yunikorn-core/pkg/log"
)

type PreemptionContext struct {
	node        *Node
	requiredAsk *Allocation
	application *Application
	allocations []*Allocation
}

type filteringResult struct {
	totalAllocations            int // total number of allocations
	requiredNodeAllocations     int // number of requiredNode (daemon set) allocations that cannot be preempted
	atLeastOneResNotMatched     int // number of allocations where there's no single resource type that would match
	higherPriorityAllocations   int // number of allocations with higher priority
	alreadyPreemptedAllocations int // number of allocations already preempted
	releasedPhAllocations       int // number of ph allocations released
}

func getRateLimitedReqNodeLog() *log.RateLimitedLogger { _ = "STUB: not implemented"; return nil }

func NewRequiredNodePreemptor(node *Node, requiredAsk *Allocation, application *Application) *PreemptionContext {
	_ = "STUB: not implemented"
	return nil
}

func (p *PreemptionContext) tryPreemption() { _ = "STUB: not implemented"; return }

// Are there any victims/asks to preempt?

func (p *PreemptionContext) filterAllocations() filteringResult {
	_ = "STUB: not implemented"
	return *new(filteringResult)
}

// skip daemon set pods and higher priority allocation

// skip if the allocation is already being preempted

// at least one of the required ask resource should match, otherwise skip

// skip placeholder tasks which are marked released

// sort based on the following criteria in the specified order:
// 1. By type (regular pods, opted out pods, driver/owner pods),
// 2. By priority (least priority ask placed first),
// 3. By Create time or age of the ask (younger ask placed first),
// 4. By resource (ask with lesser allocated resources placed first)
func (p *PreemptionContext) sortAllocations() { _ = "STUB: not implemented"; return }

func (p *PreemptionContext) GetVictims() []*Allocation { _ = "STUB: not implemented"; return nil }

// Did we found the useful set of victims?

// for test only
func (p *PreemptionContext) getAllocations() []*Allocation { _ = "STUB: not implemented"; return nil }
