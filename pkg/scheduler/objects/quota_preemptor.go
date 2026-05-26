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

type QuotaPreemptionContext struct {
	queue               *Queue
	maxResource         *resources.Resource
	guaranteedResource  *resources.Resource
	allocatedResource   *resources.Resource
	preemptingResource  *resources.Resource
	preemptableResource *resources.Resource
	allocations         []*Allocation
	results             *QuotaPreemptionResults
}

type QuotaPreemptionResults struct {
	selectedVictims  []*Allocation
	preemptedVictims []*Allocation
	claimedResource  *resources.Resource
}

func NewQuotaPreemptor(queue *Queue) *QuotaPreemptionContext { _ = "STUB: not implemented"; return nil }

func (qpc *QuotaPreemptionContext) tryPreemption() {
	_ = "STUB: not implemented"
	// Get Preemptable Resource
	return
}

// this MUST always be run in top-down manner starting from the root queue.
// This assumes that parent queue will not call this for leaf queues if quota preemption is already running for parent queue.
// Use tryAcquirePreemption to safely mark the quota preemption running for queue before calling this function.
// isQuotaPreemptionRunning is already set atomically by tryAcquirePreemption before this function is called.
// isQuotaPreemptionRunning SHOULD be cleared by the caller (via setQuotaPreemptionState(false)).
func (qpc *QuotaPreemptionContext) tryPreemptionInternal() { _ = "STUB: not implemented"; return }

// Filter the allocations

// Sort the allocations

// Preempt the victims

// getChildQueuesPreemptableResource Compute leaf queue's preemptable resource distribution from the parent's preemptable resource.
// Starts with immediate children of parent, compute each child distribution from its parent preemptable resource and repeat the same
// for all children at all levels until end leaf queues processed recursively.
// In order to achieve a fair distribution of parent's preemptable resource among its children,
// Higher (relatively) the usage is, higher the preemptable resource would be resulted in.
// Usage above guaranteed (if set) is only considered to derive the preemptable resource.
func getChildQueuesPreemptableResource(queue *Queue, parentPreemptableResource *resources.Resource, childQueues map[*Queue]*QuotaPreemptionContext) {
	_ = "STUB: not implemented"
	return
}

// Sum of all children preemptable resources

// Preemptable resource of all children

// Traverse each child and calculate its own preemptable resource. Preemptable resource is the amount of resources used above than the guaranteed set.
// In case guaranteed not set, entire used resources is treated as preemptable resource.
// Total preemptable resource (sum of all children's preemptable resources) would be calculated along the way.

// Skip child if there is no usage or usage below or equals guaranteed

// Second pass: Traverse each child and calculate percentage of each resource type based on total preemptable resource.
// Apply percentage on parent's preemptable resource to derive its individual distribution
// or share of resources to be preempted.

// setPreemptableResources Get the preemptable resources for the queue
// Subtracting the usage from the max resource gives the preemptable resources.
// It could contain both positive and negative values. Only negative values are preemptable.
// In addition, derive the minimum preemptable resources over parents based on guaranteed resources recursively
// and do the minimum of this with earlier preemptable resources to derive the net preemptable resources
func (qpc *QuotaPreemptionContext) setPreemptableResources() { _ = "STUB: not implemented"; return }

// Keep only the resource type which needs to be preempted

// Keep only the resource type which needs to be preempted

// Min (current queue preemptable resources, Min(preemptable resources across parents based on guaranteed resources) )

// filterAllocations Filter the allocations running in the queue suitable for choosing as victims
func (qpc *QuotaPreemptionContext) filterAllocations() { _ = "STUB: not implemented"; return }

// Traverse allocations running in the queue

// at least one of a preemptable resource type should match with a potential victim

// skip allocations which require a specific node

// skip already released allocations

// skip already preempted allocations

// sortAllocations Sort the allocations running in the queue
func (qpc *QuotaPreemptionContext) sortAllocations() { _ = "STUB: not implemented"; return }

// preemptVictims Preempt the victims to enforce the new max resources.
// When both max and guaranteed resources are set and equal, to comply with law of preemption "Ensure usage doesn't go below guaranteed resources",
// preempt victims on best effort basis. So, preempt victims as close as possible to the required resource.
// Otherwise, exceeding above the required resources slightly is acceptable for now.
func (qpc *QuotaPreemptionContext) preemptVictims() { _ = "STUB: not implemented"; return }

// Keep collecting the victims until preemptable resource reaches

// reverse to try next victim
