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
	"github.com/apache/yunikorn-core/pkg/common/resources"
)

// SortAllocations Sort allocations based on the following criteria in the specified order:
// 1. By type (regular pods, opted out pods, driver/owner pods),
// 2. By priority (least priority ask placed first),
// 3. By Create time or age of the ask (younger ask placed first),
// 4. By resource (ask with lesser allocated resources placed first)
func SortAllocations(allocations []*Allocation) { _ = "STUB: not implemented"; return }

// sort based on the type
// regular pod
// driver/owner pod

// opted out pod

// sort based on the priority

// sort based on the age

// sort based on the allocated resource

func SortAllocationsBasedOnAsk(allocations []*Allocation, total, ask *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

// sort based on the priority

// sort based on the age (limiting the boundary to hour max)

// sort based on the allocated resource

// scoreAllocation generates a relative score for an allocation. Lower-scored allocations are considered more likely
// preemption candidates. Tasks which have opted into preemption are considered first, then tasks which are not
// application originators.
func scoreAllocationBasedOnAsk(allocation *Allocation, ask *resources.Resource) uint64 {
	_ = "STUB: not implemented"
	return 0
}
