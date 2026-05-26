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

package scheduler

import (
	"time"

	"github.com/looplab/fsm"

	"github.com/apache/yunikorn-core/pkg/common/configs"
	"github.com/apache/yunikorn-core/pkg/common/resources"
	"github.com/apache/yunikorn-core/pkg/common/security"
	"github.com/apache/yunikorn-core/pkg/locking"
	"github.com/apache/yunikorn-core/pkg/scheduler/objects"
	"github.com/apache/yunikorn-core/pkg/scheduler/placement"
	"github.com/apache/yunikorn-core/pkg/scheduler/policies"
	"github.com/apache/yunikorn-core/pkg/webservice/dao"
	"github.com/apache/yunikorn-scheduler-interface/lib/go/si"
)

type PartitionContext struct {
	RmID string // the RM the partition belongs to
	Name string // name of the partition

	// Private fields need protection
	root                   *objects.Queue                  // start of the queue hierarchy
	applications           map[string]*objects.Application // applications assigned to this partition
	completedApplications  map[string]*objects.Application // completed applications from this partition
	rejectedApplications   map[string]*objects.Application // rejected applications from this partition
	nodes                  objects.NodeCollection          // nodes assigned to this partition
	placementManager       *placement.AppPlacementManager  // placement manager for this partition
	partitionManager       *partitionManager               // manager for this partition
	stateMachine           *fsm.FSM                        // the state of the partition for scheduling
	stateTime              time.Time                       // last time the state was updated (needed for cleanup)
	userGroupCache         *security.UserGroupCache        // user cache per partition
	totalPartitionResource *resources.Resource             // Total node resources
	allocations            int                             // Number of allocations on the partition
	reservations           int                             // number of reservations
	placeholderAllocations int                             // number of placeholder allocations
	preemptionEnabled      bool                            // whether preemption is enabled or not
	quotaPreemptionEnabled bool                            // whether quota preemption is enabled or not
	foreignAllocs          map[string]*objects.Allocation  // foreign (non-Yunikorn) allocations
	appQueueMapping        *objects.AppQueueMapping        // appID mapping to queues

	// The partition write lock must not be held while manipulating an application.
	// Scheduling is running continuously as a lock free background task. Scheduling an application
	// acquires a write lock of the application object. While holding the write lock a list of nodes is
	// requested from the partition. This requires a read lock on the partition.
	// If the partition write lock is held while manipulating an application a dead lock could occur.
	// Since application objects handle their own locks there is no requirement to hold the partition lock
	// while manipulating the application.
	// Similarly adding, updating or removing a node or a queue should only hold the partition write lock
	// while manipulating the partition information not while manipulating the underlying objects.
	locking.RWMutex
}

func newPartitionContext(conf configs.PartitionConfig, rmID string, cc *ClusterContext, silence bool) (*PartitionContext, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Initialise the partition.
// If the silence flag is set to true, the function will not log queue creation or node sorting policy, update limit settings, or send a queue event.
func (pc *PartitionContext) initialPartitionFromConfig(conf configs.PartitionConfig, silence bool) error {
	_ = "STUB: not implemented"
	return nil
}

// Setup the queue structure: root first it should be the only queue at this level
// Add the rest of the queue structure recursively

// recursively add the queues to the root

// We need to pass in the locked version of the GetQueue function.
// Placing an application will not have a lock on the partition context.

// get the user group cache for the partition

// update limit settings: start at the root

// NOTE: this is a lock free call. It should only be called holding the PartitionContext lock.
// If the silence flag is set to true, the function will not log when setting the node sorting policy.
func (pc *PartitionContext) updateNodeSortingPolicy(conf configs.PartitionConfig, silence bool) {
	_ = "STUB: not implemented"
	return
}

// NOTE: this is a lock free call. It should only be called holding the PartitionContext lock.
func (pc *PartitionContext) updatePreemption(conf configs.PartitionConfig) {
	_ = "STUB: not implemented"
	return
}

func (pc *PartitionContext) updatePartitionDetails(conf configs.PartitionConfig) error {
	_ = "STUB: not implemented"
	// the following piece of code (before pc.Lock()) must be performed without locking
	// to avoid lock order differences between PartitionContext and AppPlacementManager
	return nil
}

// start at the root: there is only one queue

// update the root queue

// update the rest of the queues recursively

// update limit settings: start at the root

// Process the config structure and create a queue info tree for this partition.
// If the silence flag is set to true, the function will neither log the queue creation nor send a queue event.
func (pc *PartitionContext) addQueue(conf []configs.QueueConfig, parent *objects.Queue, silence bool) error {
	_ = "STUB: not implemented"
	// create the queue at this level
	return nil
}

// recursive create the queues below

// Update the passed in queues and then do this recursively for the children
//
// NOTE: this is a lock free call. It should only be called holding the PartitionContext lock.
func (pc *PartitionContext) updateQueues(config []configs.QueueConfig, parent *objects.Queue) error {
	_ = "STUB: not implemented"
	// get the name of the passed in queue
	return nil
}

// keep track of which children we have updated

// walk over the queues recursively

// special call to convert to a real policy from the property

// remove all children that were not visited

// Mark the partition  for removal from the system.
// This can be executed multiple times and is only effective the first time.
// The current cleanup sequence is "immediate". This is implemented to allow a graceful cleanup.
func (pc *PartitionContext) markPartitionForRemoval() { _ = "STUB: not implemented"; return }

// Get the state of the partition.
// No new nodes and applications will be accepted if stopped or being removed.
func (pc *PartitionContext) isDraining() bool { _ = "STUB: not implemented"; return false }

func (pc *PartitionContext) isStopped() bool { _ = "STUB: not implemented"; return false }

// Handle the state event for the partition.
// The state machine handles the locking.
func (pc *PartitionContext) handlePartitionEvent(event objects.ObjectEvent) error {
	_ = "STUB: not implemented"
	return nil
}

// handle the same state transition not nil error (limit of fsm).

// Get the placement manager. The manager could change when we process the configuration changes
// we thus need to lock.
func (pc *PartitionContext) getPlacementManager() *placement.AppPlacementManager {
	_ = "STUB: not implemented"
	return nil
}

// AddApplication adds a new application to the partition.
// Runs the placement rules for the queue resolution. Creates a new dynamic queue if the queue does not yet
// exists.
// NOTE: this is a lock free call. It must NOT be called holding the PartitionContext lock.
func (pc *PartitionContext) AddApplication(app *objects.Application) error {
	_ = "STUB: not implemented"
	return nil
}

// Check if the app exists

// Resolve the queue for this app using the placement rules
// We either have an error or a queue name is set on the application.

// lock the partition and make the last change: we need to do this before creating the queues.
// queue cleanup might otherwise remove the queue again before we can add the application

// we have a queue name either from placement or direct, get the queue

// create the queue if necessary

// check the queue: is a leaf queue

// set resources based on tags, but only if the queue is dynamic (unmanaged)

// check only for gang request
// - make sure the taskgroup request fits in the maximum set for the queue hierarchy
// - task groups should only be used in FIFO queues
// if the check fails remove the app from the queue again

// check the queue sorting

// all is OK update the app and add it to the partition

// Remove the application from the partition.
// This does not fail and handles missing app/queue/node/allocations internally
func (pc *PartitionContext) removeApplication(appID string) []*objects.Allocation {
	_ = "STUB: not implemented"
	// update the partition details, must be locked but all other updates should not hold partition lock
	return nil
}

// Remove all asks and thus all reservations and pending resources (queue included)

// Remove app from queue

// Remove appID mapping

// Remove all allocations

// Remove all allocations from node(s) (queues have been updated already)

// track the number of allocations

// Locked updates of the partition tracking info
func (pc *PartitionContext) removeAppInternal(appID string) *objects.Application {
	_ = "STUB: not implemented"
	return nil
}

// Remove from applications map

// remove from partition then cleanup underlying objects

func (pc *PartitionContext) GetApplication(appID string) *objects.Application {
	_ = "STUB: not implemented"
	return nil
}

func (pc *PartitionContext) getApplication(appID string) *objects.Application {
	_ = "STUB: not implemented"
	return nil
}

func (pc *PartitionContext) getRejectedApplication(appID string) *objects.Application {
	_ = "STUB: not implemented"
	return nil
}

// GetQueue returns queue from the structure based on the fully qualified name.
// Wrapper around the unlocked version getQueueInternal()
// Visible by tests
func (pc *PartitionContext) GetQueue(name string) *objects.Queue {
	_ = "STUB: not implemented"
	return nil
}

// Get the queue from the structure based on the fully qualified name.
// The name is not syntax checked and must be valid.
// Returns nil if the queue is not found otherwise the queue object.
//
// NOTE: this is a lock free call. It should only be called holding the PartitionContext lock.
func (pc *PartitionContext) getQueueInternal(name string) *objects.Queue {
	_ = "STUB: not implemented"
	// start at the root
	return nil
}

// no input

// walk over the parts going down towards the requested queue

// if child not found break out and return

// GetPartitionQueues builds the queue info for the whole queue structure to pass to the webservice
func (pc *PartitionContext) GetPartitionQueues() dao.PartitionQueueDAOInfo {
	_ = "STUB: not implemented"
	return *new(dao.PartitionQueueDAOInfo)
}

// GetPlacementRules returns the current active rule set as dao to expose to the webservice
func (pc *PartitionContext) GetPlacementRules() []*dao.RuleDAO {
	_ = "STUB: not implemented"
	return nil
}

// createRecoveryQueue creates the recovery queue to add to the hierarchy
func (pc *PartitionContext) createRecoveryQueue() (*objects.Queue, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Create a queue with full hierarchy. This is called when a new queue is created from a placement rule.
// The final leaf queue does not exist otherwise we would not get here.
// This means that at least 1 queue (a leaf queue) will be created
func (pc *PartitionContext) createQueue(name string, user security.UserGroup) (*objects.Queue, error) {
	_ = "STUB: not implemented"
	// find the queue furthest down the hierarchy that exists
	return nil, nil
}

// Check the ACL before we really create
// The existing parent queue is the lowest we need to look at

// everything is checked and there should be no errors

// Get a node from the partition by nodeID.
func (pc *PartitionContext) GetNode(nodeID string) *objects.Node {
	_ = "STUB: not implemented"
	return nil
}

// AddNode adds the node to the partition. Updates the partition and root queue resources if the node is added
// successfully to the partition.
// NOTE: this is a lock free call. It must NOT be called holding the PartitionContext lock.
func (pc *PartitionContext) AddNode(node *objects.Node) error {
	_ = "STUB: not implemented"
	return nil
}

// updatePartitionResource updates the partition resources based on the change of the node information.
// The delta is added to the total partition resources. A removal or decrease MUST be negative.
// The passed in delta is not changed and only read.
func (pc *PartitionContext) updatePartitionResource(delta *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

// remove any zero values from the final resource definition

// set the root queue size

// addNodeToList adds a node to the partition, and updates the metrics & resource tracking information
// if the node was added successfully to the partition.
// NOTE: this is a lock free call. It must NOT be called holding the PartitionContext lock.
func (pc *PartitionContext) addNodeToList(node *objects.Node) error {
	_ = "STUB: not implemented"
	// we don't grab a lock here because we only update pc.nodes which is internally protected
	return nil
}

// removeNodeFromList removes the node from the list of partition nodes.
func (pc *PartitionContext) removeNodeFromList(nodeID string) *objects.Node {
	_ = "STUB: not implemented"
	return nil
}

// Remove node from list of tracked nodes

// removeNode removes a node from the partition. It returns all released and confirmed allocations.
// The released allocations are all linked to the current node.
// The confirmed allocations are real allocations that are linked to placeholders on the current node and are linked to
// other nodes.
// NOTE: this is a lock free call. It must NOT be called holding the PartitionContext lock.
func (pc *PartitionContext) removeNode(nodeID string) ([]*objects.Allocation, []*objects.Allocation) {
	_ = "STUB: not implemented"
	return nil, nil
}

// remove the node: it will no longer be seen by the scheduling cycle

// unreserve all the apps that were reserved on the node.
// The node is not reachable anymore unless you have the pointer.

// cleanup the allocations linked to the node. do this before changing the root queue max: otherwise if
// scheduling and removal of a node race on a full cluster we could cause all headroom to disappear for
// the time the allocations are not removed.

// update the resource linked to this node, all allocations are removed, queue usage should have decreased
// The delta passed in must be negative: the delta is always added

// removeNodeAllocations removes all allocations that are assigned to a node as part of the node removal. This is not part
// of the node object as updating the applications and queues is the only goal. Applications and queues are not accessible
// from the node. The removed and confirmed allocations are returned.
// NOTE: this is a lock free call. It must NOT be called holding the PartitionContext lock.
func (pc *PartitionContext) removeNodeAllocations(node *objects.Node) ([]*objects.Allocation, []*objects.Allocation) {
	_ = "STUB: not implemented"
	return nil, nil
}

// walk over all allocations still registered for this node

// since we are not locking the node and or application we could have had an update while processing
// note that we do not return the allocation if the app or allocation is not found and assume that it
// was already removed

// Processing a removal while in the Completing state could race with the state change.
// Retrieve the queue early before a possible race.

// check for an inflight replacement.

// allocation to update the ask on: this needs to happen on the real alloc never the placeholder

// placeholder gets handled differently from normal

// Check if the real allocation is made on the same node if not we should trigger a confirmation of
// the replacement. Trigger the replacement only if it is NOT on the same node.
// If it is on the same node we just keep going as the real allocation will be unlinked as a result of
// the removal of this placeholder. The ask update will trigger rescheduling later for the real alloc.

// ignore the return as that is the same as alloc, the alloc is gone after this call

// we need to check the resources equality

// Any negative value in the delta means that at least one of the requested resource in the
// placeholder is larger than the real allocation. The nodes are correct the queue needs adjusting.
// The reverse case is handled during allocation.

// this looks incorrect but the delta is negative and the result will be a real decrease

// this should not happen as we really decrease the value

// track what we confirm on the other node to confirm it in the shim and get is bound

// the allocation is removed so add it to the list that we return

// unlink the placeholder and allocation

// mark ask as unallocated to get it re-scheduled

// check allocations on the app

// remove preempted resources

// the allocation is removed so add it to the list that we return

// track the number of allocations: decrement the released allocation AND increment with the confirmed

func (pc *PartitionContext) calculateOutstandingRequests() []*objects.Allocation {
	_ = "STUB: not implemented"
	return nil
}

// Try regular allocation for the partition
// Lock free call this all locks are taken when needed in called functions
func (pc *PartitionContext) tryAllocate() *objects.AllocationResult {
	_ = "STUB: not implemented"
	return nil
}

// nothing to do just return

// try allocating from the root down

// Try process reservations for the partition
// Lock free call this all locks are taken when needed in called functions
func (pc *PartitionContext) tryReservedAllocate() *objects.AllocationResult {
	_ = "STUB: not implemented"
	return nil
}

// nothing to do just return

// try allocating from the root down

// Try process placeholder for the partition
// Lock free call this all locks are taken when needed in called functions
func (pc *PartitionContext) tryPlaceholderAllocate() *objects.AllocationResult {
	_ = "STUB: not implemented"
	return nil
}

// nothing to do just return

// try allocating from the root down

// pass the release back to the RM via the cluster context

// Process the allocation and make the left over changes in the partition.
// NOTE: this is a lock free call. It must NOT be called holding the PartitionContext lock.
func (pc *PartitionContext) allocate(result *objects.AllocationResult) *objects.AllocationResult {
	_ = "STUB: not implemented"
	// find the app make sure it still exists
	return nil
}

// find the node make sure it still exists
// if the node was passed in use that ID instead of the one from the allocation
// the node ID is set when a reservation is allocated on a non-reserved node

// attempt to deallocate

// reservations were cancelled during the processing

// reservation

// unreserve

// remove the link to the reserved node

// track the number of allocations

// pass the allocation result back to the RM via the cluster context

// Process the reservation in the scheduler
// Lock free call this must be called holding the context lock
func (pc *PartitionContext) reserve(app *objects.Application, node *objects.Node, ask *objects.Allocation) {
	_ = "STUB: not implemented"
	return
}

// check if ask has reserved already, cannot have multiple reservations for one ask

// We should not see a reservation for this ask yet
// sanity check the node that is reserved: same node just be done
// different node: fix it, unreserve the old node and reserve the new one
// this is all to safeguard the system it should never happen.

// same nodeID we do not need to do anything

// all ok, add the reservation to the app, this will also reserve the node

// add the reservation to the queue list

// unReserve removes the reservation from the objects in the scheduler
// NOTE: this is a lock free call. It must NOT be called holding the PartitionContext lock.
func (pc *PartitionContext) unReserve(app *objects.Application, node *objects.Node, ask *objects.Allocation) {
	_ = "STUB: not implemented"
	// remove the reservation of the app, this will also unReserve the node
	return
}

// remove the reservation of the queue

// Create an ordered node iterator based on the node sort policy set for this partition.
// The iterator is nil if there are no unreserved nodes available.
func (pc *PartitionContext) GetNodeIterator() objects.NodeIterator {
	_ = "STUB: not implemented"
	return *new(objects.NodeIterator)
}

// Create an ordered node iterator based on the node sort policy set for this partition.
// The iterator is nil if there are no nodes available.
func (pc *PartitionContext) GetFullNodeIterator() objects.NodeIterator {
	_ = "STUB: not implemented"
	return *new(objects.NodeIterator)
}

// Updated the allocations counter for the partition
func (pc *PartitionContext) updateAllocationCount(allocs int) { _ = "STUB: not implemented"; return }

func (pc *PartitionContext) GetTotalPartitionResource() *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

func (pc *PartitionContext) GetAllocatedResource() *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

func (pc *PartitionContext) GetTotalAllocationCount() int { _ = "STUB: not implemented"; return 0 }

func (pc *PartitionContext) GetTotalNodeCount() int { _ = "STUB: not implemented"; return 0 }

// GetApplications returns a slice of the current applications tracked by the partition.
func (pc *PartitionContext) GetApplications() []*objects.Application {
	_ = "STUB: not implemented"
	return nil
}

// GetCompletedApplications returns a slice of the completed applications tracked by the partition.
func (pc *PartitionContext) GetCompletedApplications() []*objects.Application {
	_ = "STUB: not implemented"
	return nil
}

// GetRejectedApplications returns a slice of the rejected applications tracked by the partition.
func (pc *PartitionContext) GetRejectedApplications() []*objects.Application {
	_ = "STUB: not implemented"
	return nil
}

func (pc *PartitionContext) getAppsState(appMap map[string]*objects.Application, state string) []string {
	_ = "STUB: not implemented"
	return nil
}

// getAppsByState returns a slice of applicationIDs for the current applications filtered by state
// Completed and Rejected applications are tracked in a separate map and will never be included.
func (pc *PartitionContext) getAppsByState(state string) []string {
	_ = "STUB: not implemented"
	return nil
}

// getRejectedAppsByState returns a slice of applicationIDs for the rejected applications filtered by state.
func (pc *PartitionContext) getRejectedAppsByState(state string) []string {
	_ = "STUB: not implemented"
	return nil
}

// getCompletedAppsByState returns a slice of applicationIDs for the completed applicationIDs filtered by state.
func (pc *PartitionContext) getCompletedAppsByState(state string) []string {
	_ = "STUB: not implemented"
	return nil
}

// cleanupExpiredApps cleans up applications in the Expired state from the three tracking maps
func (pc *PartitionContext) cleanupExpiredApps() { _ = "STUB: not implemented"; return }

// GetNodes returns a slice of all nodes unfiltered from the iterator
func (pc *PartitionContext) GetNodes() []*objects.Node { _ = "STUB: not implemented"; return nil }

// UpdateAllocation adds or updates an Allocation. If the Allocation has no NodeID specified, it is considered a
// pending allocation and processed appropriate. This call is idempotent, and can be called multiple times with the
// same allocation (such as on change updates from the shim)
// Upon successfully processing, two flags are returned: requestCreated (if a new request was added) and allocCreated (if an allocation was satisifed).
// This can be used by callers that need this information to take further action.
// NOTE: this is a lock free call. It must NOT be called holding the PartitionContext lock.
func (pc *PartitionContext) UpdateAllocation(alloc *objects.Allocation) (requestCreated bool, allocCreated bool, err error) {
	_ = "STUB: not implemented" //nolint:funlen
	// cannot do anything with a nil alloc, should only happen if the shim broke things badly
	return false, false, nil
}

// find application

// find node if one is specified

// check to see if allocation exists already on app

// handle new allocation

// new request

// new allocation already assigned

// Increase the queue resource usage at any cost even if allocation put up the usage over the max resources.
// Quota preemption delay (only if set) used before restart cannot be adjusted based on the lost time after restart.
// So, override the quota preemption time with the configured delay again so that preemption would be triggerred once the delay expires.

// since this is an update, check for resource change and process that first

// resources have changed, update them on application, which also handles queue and user tracker updates
// Increase the queue resource usage at any cost even if changed (+ve) resources put up the usage over the max resources.
// In case quota preemption set but not completed, usage would be brought down as part of enforcement through preemption when the already set delay expires.
// In case quota preemption set and completed already, configured delay would be set again and
// usage would be brought down when the newly set delay expires.

// update node if allocation was previously allocated

// transitioning from requested to allocated

// Increase the queue resource usage at any cost even if ask accommodated earlier based on the old max resources causes usage overflow based on the current max resources now.
// In case quota preemption set but not completed, usage would be brought down as part of enforcement through preemption when the already set delay expires.
// In case quota preemption set and completed already, configured delay would be set again and
// usage would be brought down when the newly set delay expires.

func (pc *PartitionContext) handleForeignAllocation(allocationKey, applicationID, nodeID string, node *objects.Node, alloc *objects.Allocation) (requestCreated bool, allocCreated bool, err error) {
	_ = "STUB: not implemented"
	return false, false, nil
}

func (pc *PartitionContext) convertUGI(ugi *si.UserGroupInformation, forced bool) (security.UserGroup, error) {
	_ = "STUB: not implemented"
	return *new(security.UserGroup), nil
}

// getOrStoreForeignAlloc returns whether the allocation already exists or stores it if it's new
func (pc *PartitionContext) getOrStoreForeignAlloc(alloc *objects.Allocation) bool {
	_ = "STUB: not implemented"
	return false
}

// calculate overall nodes resource usage and returns a map as the result,
// where the key is the resource name, e.g memory, and the value is a []int,
// which is a slice with 10 elements,
// each element represents a range of resource usage,
// such as
//
//	0: 0%->10%
//	1: 10% -> 20%
//	...
//	9: 90% -> 100%
//
// the element value represents number of nodes fall into this bucket.
// if slice[9] = 3, this means there are 3 nodes resource usage is in the range 80% to 90%.
//
// NOTE: this is a lock free call. It must NOT be called holding the PartitionContext lock.
func (pc *PartitionContext) calculateNodesResourceUsage() map[string][]int {
	_ = "STUB: not implemented"
	return nil
}

// Consider over-allocated node as 100% utilized.

// processAllocationRelease processes the releases from the RM and removes the allocation(s) as requested.
// Updates the application which can trigger an application state change.
func (pc *PartitionContext) processAllocationRelease(release *si.AllocationRelease, app *objects.Application) []*objects.Allocation {
	_ = "STUB: not implemented"
	return nil
}

// when allocationKey is not specified, remove all allocations from the app

// if we have an allocationKey the termination type is important

// removeAllocation removes the referenced allocation(s) from the applications and nodes
// NOTE: this is a lock free call. It must NOT be called holding the PartitionContext lock.
func (pc *PartitionContext) removeAllocation(release *si.AllocationRelease) ([]*objects.Allocation, *objects.Allocation) {
	_ = "STUB: not implemented"
	return nil, nil
}

// no app nothing to do everything should already be clean

// **** DO NOT MOVE **** this must be called before any allocations are released.
// Processing a removal while in the Completing state could race with the state change. The race occurs between
// removing the allocation and updating the queue after node processing. If the state change removes the queue link
// before we get to updating the queue after the node we leave the resources as allocated on the queue. The queue
// will always exist at this point. Retrieving the queue now sidesteps this.

// for each allocation to release, update the node and queue.

// we need to check the resources equality

// Any negative value in the delta means that at least one of the requested resource in the
// placeholder is larger than the real allocation. The node and queue need adjusting.
// The reverse case is handled during allocation.

// This looks incorrect but the delta is negative and the result will be an increase of the
// total tracked. The total will later be deducted from the queue usage.

// replacements could be on a different node and different size handle all cases

// this is the real swap on the node, adjust usage if needed

// we have already added the real allocation to the new node, just remove the placeholder

// all non replacement are real removes: must update the queue usage

// if confirmed is set we can assume there will just be one alloc in the released
// that allocation was already released by the shim, so clean up released

// track the number of allocations, when we replace the result is no change

// if the termination type is TIMEOUT/PREEMPTED_BY_SCHEDULER, we don't notify the shim,
// because the release that is processed now is a confirmation returned by the shim to the core

// handle ask releases as well

// updatePhAllocationCount checks the released allocations and updates the partition context counter of allocated
// placeholders.
func (pc *PartitionContext) updatePhAllocationCount(released []*objects.Allocation) {
	_ = "STUB: not implemented"
	// all releases are collected: placeholder count needs updating for all placeholder releases
	// regardless of what happens later
	return
}

func (pc *PartitionContext) removeForeignAllocation(allocID string) {
	_ = "STUB: not implemented"
	return
}

func (pc *PartitionContext) GetCurrentState() string { _ = "STUB: not implemented"; return "" }

func (pc *PartitionContext) GetStateTime() time.Time {
	_ = "STUB: not implemented"
	return *new(time.Time)
}

func (pc *PartitionContext) GetNodeSortingPolicyType() policies.SortingPolicy {
	_ = "STUB: not implemented"
	return *new(policies.SortingPolicy)
}

func (pc *PartitionContext) GetNodeSortingResourceWeights() map[string]float64 {
	_ = "STUB: not implemented"
	return nil
}

func (pc *PartitionContext) IsPreemptionEnabled() bool { _ = "STUB: not implemented"; return false }

func (pc *PartitionContext) IsQuotaPreemptionEnabled() bool {
	_ = "STUB: not implemented"
	return false
}

func (pc *PartitionContext) moveTerminatedApp(appID string) { _ = "STUB: not implemented"; return }

// nothing to do if the app is not found on the partition

// new ID as completedApplications map key, use negative value to get a divider

func (pc *PartitionContext) AddRejectedApplication(rejectedApplication *objects.Application, rejectedMessage string) {
	_ = "STUB: not implemented"
	return
}

func (pc *PartitionContext) incPhAllocationCount() { _ = "STUB: not implemented"; return }

func (pc *PartitionContext) decPhAllocationCount(num int) { _ = "STUB: not implemented"; return }

func (pc *PartitionContext) getPhAllocationCount() int { _ = "STUB: not implemented"; return 0 }

func (pc *PartitionContext) incReservationCount() { _ = "STUB: not implemented"; return }

func (pc *PartitionContext) decReservationCount(num int) { _ = "STUB: not implemented"; return }

func (pc *PartitionContext) getReservationCount() int { _ = "STUB: not implemented"; return 0 }
