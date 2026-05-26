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
	"time"

	"github.com/apache/yunikorn-core/pkg/common/resources"
	"github.com/apache/yunikorn-scheduler-interface/lib/go/si"
)

var (
	preemptAttemptFrequency        = 15 * time.Second
	preemptCheckConcurrency        = 10
	scoreFitMax             uint64 = 1 << 32
	scoreOriginator         uint64 = 1 << 33
	scoreNoPreempt          uint64 = 1 << 34
	scoreUnfit              uint64 = 1 << 35
)

// Preemptor encapsulates the functionality required for preemption victim selection
type Preemptor struct {
	application     *Application        // application containing ask
	queue           *Queue              // queue to preempt for
	queuePath       string              // path of queue to preempt for
	headRoom        *resources.Resource // current queue headroom
	preemptionDelay time.Duration       // preemption delay
	ask             *Allocation         // ask to be preempted for
	iterator        NodeIterator        // iterator to enumerate all nodes
	nodesTried      bool                // flag indicating that scheduling has already been tried on all nodes

	// lazily-populated work structures
	allocationsByQueue map[string]*QueuePreemptionSnapshot // map of queue snapshots by queue path
	queueByAlloc       map[string]*QueuePreemptionSnapshot // map of queue snapshots by allocationKey
	allocationsByNode  map[string][]*Allocation            // map of allocation by nodeID
	nodeAvailableMap   map[string]*resources.Resource      // map of available resources by nodeID
}

// QueuePreemptionSnapshot is used to track a snapshot of a queue for preemption
type QueuePreemptionSnapshot struct {
	Parent             *QueuePreemptionSnapshot // snapshot of parent queue
	QueuePath          string                   // fully qualified path to queue
	Leaf               bool                     // true if queue is a leaf queue
	AllocatedResource  *resources.Resource      // allocated resources
	PreemptingResource *resources.Resource      // resources currently flagged for preemption
	MaxResource        *resources.Resource      // maximum resources for this queue
	GuaranteedResource *resources.Resource      // guaranteed resources for this queue
	PotentialVictims   []*Allocation            // list of allocations which could be preempted
	AskQueue           *QueuePreemptionSnapshot // snapshot of ask or preemptor queue
}

// NewPreemptor creates a new preemptor. The preemptor itself is not thread safe, and assumes the application lock is held.
func NewPreemptor(application *Application, headRoom *resources.Resource, preemptionDelay time.Duration, ask *Allocation, iterator NodeIterator, nodesTried bool) *Preemptor {
	_ = "STUB: not implemented"
	return nil
}

// CheckPreconditions performs simple sanity checks designed to determine if preemption should be attempted
// for an ask. If checks succeed, updates the ask preemption check time.
func (p *Preemptor) CheckPreconditions() bool {
	_ = "STUB: not implemented"

	// skip if ask is not allowed to preempt other tasks
	return false
}

// skip if ask has previously triggered preemption

// skip if ask requires a specific node (this should be handled by required node preemption algorithm)

// skip if preemption delay has not yet passed

// skip if attempt frequency hasn't been reached again

// mark this ask as having been checked recently to avoid doing extra work in the next scheduling cycle

// initQueueSnapshots ensures that snapshots have been taken of the queue
func (p *Preemptor) initQueueSnapshots() { _ = "STUB: not implemented"; return }

// initWorkingState builds helper data structures required to compute a solution
func (p *Preemptor) initWorkingState() {
	_ = "STUB: not implemented"
	// return if we have already run
	return
}

// ensure queue snapshots are populated

// build a map from NodeID to allocation and from allocationKey to queue capacities

// walk node iterator and track available resources per node

// Is Allocation daemon set?
// Has this allocation already triggered preemption?

// Take reservation delay also into account

// Cancel reservation based on its priority and waiting time in reservation queue

// node is not available, remove any potential victims from consideration

// track allocated and available resources

// sort the allocations on each node in the order we'd like to try them

// checkPreemptionQueueGuarantees verifies that it's possible to free enough resources to fit the given ask
func (p *Preemptor) checkPreemptionQueueGuarantees() bool { _ = "STUB: not implemented"; return false }

// remove each allocation in turn, validating that at some point we free enough resources to allow this ask to fit

// Is all ask's res types in ask queue still under guaranteed?

// calculateVictimsByNode takes a list of potential victims for a node and builds a list ready for the RM to process.
// Result is a list of allocations and the starting index to check for the initial preemption list.
// If the resultType is nil, the node should not be considered for preemption.
//
//nolint:funlen
func (p *Preemptor) calculateVictimsByNode(nodeAvailable *resources.Resource, potentialVictims []*Allocation) (int, []*Allocation) {
	_ = "STUB: not implemented"
	return 0, nil
}

// Initial check: Will allocation fit on node without preemption? This is possible if preemption was triggered due
// to queue limits and not node resource limits.

// return empty list so this node is considered for preemption

// get the current queue snapshot

// First pass: Check each task to see whether we are able to reduce our shortfall by preempting each
// task in turn, and filter out tasks which will cause their queue to drop below guaranteed capacity.
// If a task could be preempted without violating queue constraints, add it to either the 'head' list or the
// 'tail' list depending on whether the shortfall is reduced. If added to the 'head' list, adjust the node available
// capacity and the queue guaranteed headroom.

// check to see if removing this task will keep queue above guaranteed amount; if not, skip to the next one

// Did removing this allocation still keep the victim queue over-allocated?
// At times, over-allocation happens because of resource types in usage but not defined as guaranteed.
// So, as an additional check, res types used by ask should be either -ve or zero in victim queue remaining guaranteed resource to confirm
// some relevant useful victim is there.
// In case of victims densely populated on any specific node, checking/honouring the guaranteed quota on ask or preemptor queue
// acts as early filtering layer to carry forward only the required victims.
// For other cases like victims spread over multiple nodes, this doesn't add great value.

// Does victimQueue have space equivalent to the resource used by the victim?

// check to see if the shortfall on the node has changed

// shortfall did not change, so task should only be considered as a last resort

// shortfall was decreased, so we should keep this task on the main list and adjust usage

// removing this allocation would have reduced queue below guaranteed limits, put it back

// merge lists

// clone again

// get the current queue snapshot

// Second pass: The task ordering can no longer change. For each task, check that queue constraints would not be
// violated if the task were to be preempted. If so, discard the task. If the task can be preempted, adjust
// both the node available capacity and the queue headroom. Save the Index within the results of the first task
// which would reduce the shortfall to zero.

// check to see if removing this task will keep queue above guaranteed amount; if not, skip to the next one

// Did removing this allocation still keep the victim queue over-allocated?
// At times, over-allocation happens because of resource types in usage but not defined as guaranteed.
// So, as an additional check, res types used by ask should be either -ve or zero in victim queue remaining guaranteed resource to confirm
// some relevant useful victim is there.
// Similar checks could be added even on the ask or preemptor queue to prevent being over utilized.

// removing task does not violate queue constraints, adjust queue and node

// check if ask now fits and we haven't had this happen before

// add victim to results

// add back resources

// check to see if enough resources were freed

func (p *Preemptor) duplicateQueueSnapshots() map[string]*QueuePreemptionSnapshot {
	_ = "STUB: not implemented"
	return nil
}

// checkPreemptionPredicates calls the shim via the SI to evaluate nodes for preemption
func (p *Preemptor) checkPreemptionPredicates(predicateChecks []*si.PreemptionPredicatesArgs, victimsByNode map[string][]*Allocation) *predicateCheckResult {
	_ = "STUB: not implemented"
	// don't process empty list
	return nil
}

// sort predicate checks by number of expected preempted tasks

// sort by NodeID if StartIndex are same

// check for RM callback

// if a plugin isn't registered, assume checks will succeed and synthesize a resultType

// process each batch of checks by sending to the RM

// add goroutine for checking preemption

// wait for completion and close channel

// if resultType is successful, keep track of it

// if the best resultType we have from this batch meets all our criteria, don't run another batch

// calculateAdditionalVictims finds additional preemption victims necessary to ensure
func (p *Preemptor) calculateAdditionalVictims(nodeVictims []*Allocation) ([]*Allocation, bool) {
	_ = "STUB: not implemented"
	// clone the queue snapshots
	return nil, false
}

// get the current queue snapshot

// remove all victims previously chosen for the node

// build and sort list of potential victims

// skip already processed victim

// evaluate each potential victim in turn, stopping once sufficient resources have been freed

// check to see if removing this task will keep queue above guaranteed amount; if not, skip to the next one

// Did removing this allocation still keep the victim queue over-allocated?
// At times, over-allocation happens because of resource types in usage but not defined as guaranteed.
// So, as an additional check, res types used by ask should be either -ve or zero in victim queue remaining guaranteed resource to confirm
// some relevant useful victim is there.

// Does victimQueue have space equivalent to the resource used by the victim?

// check to see if the shortfall on the queue has changed

// remaining capacity changed, so we should keep this task

// remaining guaranteed amount in ask queue did not change, so preempting task won't help

// removing this allocation would have reduced queue below guaranteed limits, put it back

// At last, did the ask queue usage under or equals guaranteed quota after finding the additional victims?

// tryNodes attempts to find potential nodes for scheduling. For each node, potential victims are passed to
// the shim for evaluation, and the best solution found will be returned.
func (p *Preemptor) tryNodes() (string, []*Allocation, bool) {
	_ = "STUB: not implemented"
	// calculate victim list for each node
	return "", nil, false
}

// no allocations present, but node may still be available for scheduling

// identify which victims and in which order should be tried

// only check this node if there are victims or we have not already tried scheduling

//nolint: gosec

// call predicates to evaluate each node

func (p *Preemptor) TryPreemption() (*AllocationResult, bool) {
	_ = "STUB: not implemented"
	// validate that sufficient capacity can be freed
	return nil, false
}

// ensure required data structures are populated

// try to find a node to schedule on and victims to preempt

// no preemption possible

// look for additional victims in case we have not yet made enough capacity in the queue

// not enough resources were preempted

// Did victims collected so far fulfill the ask need? In case of any shortfall between the ask resource requirement
// and total victims resources, preemption won't help even though victims has been collected.

// Holds total victims resources

// Since there could be more victims than the actual need, ensure only required victims are filtered finally
// to do: There is room for improvements especially when there are more victims. victims could be chosen based
// on different criteria. for example, victims could be picked up either from specific node (bin packing) or
// from multiple nodes (fair) given the choices.

// Victims from any node is acceptable as long as chosen node has enough space to accommodate the ask
// Otherwise, preempting victims from 'n' different nodes doesn't help to achieve the goal.

// stop collecting the victims once ask resource requirement met

// add the victim resources to the total

// there is shortfall, so preemption doesn't help

// Has any victim released?
// (Placeholder ?) Allocation chosen as victim earlier in the beginning of preemption cycle but released in the meantime also should be prevented from
// proceeding further to avoid choosing the same allocation which is already at the verge of replacement process for this current preemption cycle.

// revert preempted victims (if any) to old state

// victim already released, so preemption doesn't help

// preempt the victims

// mark ask as having triggered preemption so that we don't preempt again

// notify RM that victims should be released

// reserve the selected node for the new allocation if it will fit

// Duplicate creates a copy of this snapshot into the given map by queue path
func (qps *QueuePreemptionSnapshot) Duplicate(copy map[string]*QueuePreemptionSnapshot) *QueuePreemptionSnapshot {
	_ = "STUB: not implemented"
	return nil
}

func (qps *QueuePreemptionSnapshot) GetPreemptableResource() *resources.Resource {
	_ = "STUB: not implemented"
	// No usage, so nothing to preempt
	return nil
}

// Calculate preemptable resource. +ve means Over utilized, -ve means Under utilized, 0 means correct utilization

// Keep only the resource type which needs to be preempted

// Under-utilized or completely used resource types

// Over utilized resource types

// When nothing to preempt or usage equals guaranteed in current queue, return as is.
// Otherwise, doing min calculation with parent level (for a different res types) would lead to a wrong perception
// of choosing this current queue to select the victims when that is not the fact.
// As you move down the hierarchy, results calculated at lower level has higher precedence.

// Calculate min of current (leaf) and parent queue preemptable resource using current (leaf) queue as base because overall intention
// is to preempt something from the current queue (leaf).
// There is no use for the resource types not present in current (leaf) queue but available in parent queue
// (might be because of other current queue siblings) and also leads to wrong perception.
// So minimum would be derived only for resource types in current (leaf) queue preemptable resource.

func (qps *QueuePreemptionSnapshot) GetRemainingGuaranteedResource() *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

// No Guaranteed set, so nothing remaining
// In case of guaranteed not set for queues at specific level, inherits the same from parent queue.
// If the parent too (or ancestors all the way upto root) doesn't have guaranteed set, then nil is returned.
// Otherwise, parent's guaranteed (or ancestors) would be used.

// In case ask queue has guaranteed set, its own values carries higher precedence over the parent or ancestor

// Queue (potential victim queue path) being processed currently sharing common ancestors or parent with ask queue should not propagate its
// actual remaining guaranteed to rest of queue's in the queue hierarchy downwards to let them use their own remaining guaranteed only if guaranteed
// has been set. Otherwise, propagating the remaining guaranteed downwards would give wrong perception and those queues might not be chosen
// as victims for sibling ( who is under guaranteed and starving for resources) in the same level.
// Overall, this increases the chance of choosing victims for preemptor from siblings without causing preemption storm or loop.

// GetGuaranteedResource computes the current guaranteed resources considering parent guaranteed
func (qps *QueuePreemptionSnapshot) GetGuaranteedResource() *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

// GetMaxResource computes the current max resources considering parent max
func (qps *QueuePreemptionSnapshot) GetMaxResource() *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

// AddAllocation adds an allocation to this snapshot's resource usage
func (qps *QueuePreemptionSnapshot) AddAllocation(alloc *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

// RemoveAllocation removes an allocation from this snapshot's resource usage
func (qps *QueuePreemptionSnapshot) RemoveAllocation(alloc *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

// compareAllocationLess compares two allocations for preemption. Allocations which have opted into preemption are
// considered first, then allocations which are not the originator of their associated application. Ties are broken
// by creation time, with
// then
func compareAllocationLess(left *Allocation, right *Allocation) bool {
	_ = "STUB: not implemented"
	return false
}

// scoreAllocation generates a relative score for an allocation. Lower-scored allocations are considered more likely
// preemption candidates. Tasks which have opted into preemption are considered first, then tasks which are not
// application originators.
func scoreAllocation(allocation *Allocation) uint64 { _ = "STUB: not implemented"; return 0 }

// sortVictimsForPreemption sorts allocations on each node, preferring those that have opted-in to preemption,
// those that are not originating tasks for an application, and newest first
func sortVictimsForPreemption(allocationsByNode map[string][]*Allocation) {
	_ = "STUB: not implemented"
	return
}

// sort asks which allow themselves to be preempted first

// next those that are not app originators

// finally sort by creation time descending

// batchPreemptionChecks splits predicate checks into groups by batch size
func batchPreemptionChecks(checks []*si.PreemptionPredicatesArgs, batchSize int) [][]*si.PreemptionPredicatesArgs {
	_ = "STUB: not implemented"
	return nil
}

// isAskQueueUnderGuaranteed Is Ask Queue (not in general sense) under guaranteed purely based on the ask's resource requirement?
// Traverse each ask's res type, confirm its existence in ask queue and check whether it has -ve or not.
// -ve value means over guaranteed, return false to confirm the same
// For all other cases (even if non-matching res type has -ve value), return true
func isAskQueueUnderGuaranteed(askResource *resources.Resource, askQueue *resources.Resource) bool {
	_ = "STUB: not implemented"
	return false
}

// isVictimQueueOverGuaranteed Is Victim Queue (not in general sense) over guaranteed purely based on the ask's resource requirement?
// Traverse each ask's res type, confirm its existence in victim queue and check whether it has -ve or not.
// -ve value means over guaranteed, return true to confirm the same
// For all other cases (even if non-matching res type has -ve value), return false
func isVictimQueueOverGuaranteed(askResource *resources.Resource, victimQueue *resources.Resource) bool {
	_ = "STUB: not implemented"
	return false
}
