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

	"github.com/looplab/fsm"

	"github.com/apache/yunikorn-core/pkg/common/configs"
	"github.com/apache/yunikorn-core/pkg/common/resources"
	"github.com/apache/yunikorn-core/pkg/common/security"
	"github.com/apache/yunikorn-core/pkg/locking"
	schedEvt "github.com/apache/yunikorn-core/pkg/scheduler/objects/events"
	"github.com/apache/yunikorn-core/pkg/scheduler/objects/template"
	"github.com/apache/yunikorn-core/pkg/scheduler/policies"
	"github.com/apache/yunikorn-core/pkg/webservice/dao"
)

var (
	maxPreemptionsPerQueue = 10 // maximum number of asks to attempt to preempt for in a single queue
)

// Queue structure inside Scheduler
type Queue struct {
	QueuePath string // Fully qualified path for the queue
	Name      string // Queue name as in the config etc.

	// Private fields need protection
	sortType             policies.SortPolicy       // How applications (leaf) or queues (parents) are sorted
	children             map[string]*Queue         // Only for direct children, parent queue only
	childPriorities      map[string]int32          // cached priorities for child queues
	applications         map[string]*Application   // only for leaf queue
	appPriorities        map[string]int32          // cached priorities for application
	reservedApps         map[string]int            // applications reserved within this queue, with reservation count
	parent               *Queue                    // link back to the parent in the scheduler
	pending              *resources.Resource       // pending resource for the apps in the queue
	allocatedResource    *resources.Resource       // allocated resource for the apps in the queue
	preemptingResource   *resources.Resource       // preempting resource for the apps in the queue
	prioritySortEnabled  bool                      // whether priority is used for request sorting
	priorityPolicy       policies.PriorityPolicy   // priority policy
	priorityOffset       int32                     // priority offset for this queue relative to others
	preemptionPolicy     policies.PreemptionPolicy // preemption policy
	preemptionDelay      time.Duration             // time delay before preemption is considered
	quotaPreemptionDelay time.Duration             // time delay before quota preemption is considered
	currentPriority      int32                     // the current scheduling priority of this queue

	// The queue properties should be treated as immutable the value is a merge of the
	// parent properties with the config for this queue only manipulated during creation
	// of the queue or via a queue configuration update.
	properties               map[string]string
	adminACL                 security.ACL        // admin ACL
	submitACL                security.ACL        // submit ACL
	maxResource              *resources.Resource // When not set, max = nil
	guaranteedResource       *resources.Resource // When not set, Guaranteed == 0
	isLeaf                   bool                // this is a leaf queue or not (i.e. parent)
	isManaged                bool                // queue is part of the config, not auto created
	stateMachine             *fsm.FSM            // the state of the queue for scheduling
	stateTime                time.Time           // last time the state was updated (needed for cleanup)
	maxRunningApps           uint64
	runningApps              uint64
	allocatingAcceptedApps   map[string]bool
	template                 *template.Template
	queueEvents              *schedEvt.QueueEvents
	appQueueMapping          *AppQueueMapping // appID mapping to queues
	quotaPreemptionStartTime time.Time
	isQuotaPreemptionRunning bool
	unschedAskBackoff        uint64
	askBackoffDelay          time.Duration

	locking.RWMutex
}

// newBlankQueue creates a new empty queue objects with all values initialised.
func newBlankQueue() *Queue { _ = "STUB: not implemented"; return nil }

// NewConfiguredQueue creates a new queue from scratch based on the configuration
// lock free as it cannot be referenced yet.
// If the silence flag is set to true, the function will neither log the queue creation nor send a queue event.
func NewConfiguredQueue(conf configs.QueueConfig, parent *Queue, silence bool, appQueueMapping *AppQueueMapping) (*Queue, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// update the properties

// add to the parent, we might have an overall lock already
// still need to make sure we lock the parent so we do not interfere with scheduling

// pull the properties from the parent that should be set on the child

// NewRecoveryQueue creates a recovery queue if it does not exist. The recovery queue
// is a dynamic queue, but has an invalid name so that it cannot be directly referenced.
func NewRecoveryQueue(parent *Queue, appQueueMapping *AppQueueMapping) (*Queue, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// NewDynamicQueue creates a new queue to be added to the system based on the placement rules
// A dynamically added queue can never be the root queue so parent must be set
// lock free as it cannot be referenced yet
func NewDynamicQueue(name string, leaf bool, parent *Queue, appQueueMapping *AppQueueMapping) (*Queue, error) {
	_ = "STUB: not implemented"
	// fail without a parent
	return nil, nil
}

// name might not be checked do it here

func newDynamicQueueInternal(name string, leaf bool, parent *Queue, appQueueMapping *AppQueueMapping) (*Queue, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// add to the parent, we might have a partition lock already
// still need to make sure we lock the parent so we do not interfere with scheduling

// applyTemplate uses input template to initialize properties, maxResource, and guaranteedResource
func (sq *Queue) applyTemplate(childTemplate *template.Template) { _ = "STUB: not implemented"; return }

// the resources in template are already checked

// update metrics for guaranteed and max resource

// getProperties returns a copy of the properties for this queue
// Will never return a nil, can return an empty map.
func (sq *Queue) getProperties() map[string]string { _ = "STUB: not implemented"; return nil }

// mergeProperties merges the properties from the parent queue and the config in the set from new queue
// lock free call
func (sq *Queue) mergeProperties(parent, config map[string]string) {
	_ = "STUB: not implemented"
	// clean out all existing values (handles update case)
	return
}

// Set the parent properties

// merge the config properties

func convertDelay(value string, def time.Duration) (time.Duration, error) {
	_ = "STUB: not implemented"
	return *new(time.Duration), nil
}

func priorityOffset(value string) (int32, error) { _ = "STUB: not implemented"; return 0, nil }

func applicationSortPriorityEnabled(value string) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

// filterParentProperty modifies values from parent queues where necessary
func filterParentProperty(key string, value string) string { _ = "STUB: not implemented"; return "" }

// default is always used unless explicitly specified

// priority offsets are not inherited as they are additive

// only 'disabled' should be allowed to propagate

func unschedulableAskBackoff(value string) (uint64, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// ApplyConf is the locked version of applyConf
func (sq *Queue) ApplyConf(conf configs.QueueConfig) (*resources.Resource, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// applyConf applies all the properties to the queue from the config.
// lock free call, must be called holding the queue lock or during create only.
// If the silence flag is set to true, the function will not log when setting users and groups.
// This function MUST be called holding the lock for the queue.
func (sq *Queue) applyConf(conf configs.QueueConfig, silence bool) (*resources.Resource, error) {
	_ = "STUB: not implemented"
	// Set the ACLs
	return nil, nil
}

// Change from unmanaged to managed

// if the queue is marked for removal reverse that state

// Make sure the parent flag is set correctly: config might expect auto parent type creation

// Load the max & guaranteed resources and maxApps for all but the root queue

// setPreemptionTime set the time the quota preemption should be triggered when a quota is changed.
// Updates the time if the delay is set / changes and the preemption is not running yet.
// This function MUST be called holding the lock for the queue.
func (sq *Queue) setPreemptionTime(oldMaxResource *resources.Resource, oldDelay time.Duration) {
	_ = "STUB: not implemented"
	// if quota preemption is running nothing we do not have an influence
	// if the delay for the queue is not set do not trigger preemption
	return
}

// if no current limit we should not preempt even if it was set earlier, clear the start time

// usage is below max, so not required to set anything. clear the start time if it was set earlier.

// adjust the startup based on the diff between the delays if no change

// if a delay is set later than the quota change we would like to trigger preemption even if no change for
// max resources is detected. preemption trigger will clean up if usage is below max already.

// apply the delta: this can be positive or negative does not matter. The resulting time could be in the
// past: also not an issue.

// quota has been lowered, need to set the start time.

// multiple consecutive lowering of quotas detected: check for delay change

// Quota has been increased but earlier set quota changes not yet enforced.
// Irrespective of whether quota increased from already lowered value or the original value (which is not yet enforced either ways),
// decision would be taken later based on the usage then during the scheduling cycle
// Adjust the delay only here if it has been changed

// ResetPreemptionTime reset the quota preemption variables
// Only for testing
func (sq *Queue) ResetPreemptionTime() { _ = "STUB: not implemented"; return }

// tryAcquirePreemption atomically checks all preconditions for quota preemption and marks the queue as running.
// This prevents concurrent goroutines from both passing the check before either sets the flag (TOCTOU).
// Returns true only if all conditions are met and the flag was successfully acquired.
// The caller MUST call setQuotaPreemptionState(false) when done.
func (sq *Queue) tryAcquirePreemption() bool { _ = "STUB: not implemented"; return false }

// dynamic queues do not support quota preemption
// already in progress: do not run again

// usage is below max: no need to trigger. Happens if the queue drops below the new max when pods stop.

// trigger if the time is right

// setQuotaPreemptionState set or clear the running state for quota preemption. When done the start time is also cleared
// out preventing a re-run based on the same change
func (sq *Queue) setQuotaPreemptionState(run bool) { _ = "STUB: not implemented"; return }

// getQuotaPreemptionRunning returns the running state for quota preemption.
func (sq *Queue) getQuotaPreemptionRunning() bool { _ = "STUB: not implemented"; return false }

// setResourcesFromConf sets the maxResource and guaranteedResource of the queue from the config.
func (sq *Queue) setResourcesFromConf(resource configs.Resources) error {
	_ = "STUB: not implemented"
	return nil
}

func (sq *Queue) setResources(guaranteedResource, maxResource *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

func (sq *Queue) SetResources(guaranteedResource, maxResource *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

// SetMaxRunningApps allows setting the maximum running apps on a queue
func (sq *Queue) SetMaxRunningApps(maxApps uint64) { _ = "STUB: not implemented"; return }

// setTemplate sets the template on the queue based on the config.
// lock free call, must be called holding the queue lock or during create only
func (sq *Queue) setTemplate(conf configs.ChildTemplate) error {
	_ = "STUB: not implemented"
	return nil
}

// UpdateQueueProperties updates the queue properties defined as text
func (sq *Queue) UpdateQueueProperties(oldMaxResource *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

// recovery queue properties should never be updated

// set the sorting type for parent queues

// walk over all properties and process

// if it is not defined default to fifo

// skip unknown properties just log them

// GetQueuePath returns the fully qualified path of this queue.
func (sq *Queue) GetQueuePath() string { _ = "STUB: not implemented"; return "" }

// IsDraining returns true if the queue in Draining state.
// Existing applications will still be scheduled
// No new applications will be accepted.
func (sq *Queue) IsDraining() bool { _ = "STUB: not implemented"; return false }

// IsRunning returns true if the queue in Active state.
func (sq *Queue) IsRunning() bool { _ = "STUB: not implemented"; return false }

// IsStopped returns true if the queue in Stopped state.
// The queue is skipped for scheduling in this state.
func (sq *Queue) IsStopped() bool { _ = "STUB: not implemented"; return false }

// CurrentState returns the current state of the queue in string form.
func (sq *Queue) CurrentState() string { _ = "STUB: not implemented"; return "" }

// handleQueueEvent processes the state event for the queue.
// The state machine handles the locking.
func (sq *Queue) handleQueueEvent(event ObjectEvent) error { _ = "STUB: not implemented"; return nil }

// err is nil the state transition was done

// handle the same state transition not nil error (limit of fsm).

// GetAllocatedResource returns a clone of the allocated resources for this queue.
func (sq *Queue) GetAllocatedResource() *resources.Resource { _ = "STUB: not implemented"; return nil }

// GetPreemptingResource returns a clone of the preempting resources for this queue.
func (sq *Queue) GetPreemptingResource() *resources.Resource { _ = "STUB: not implemented"; return nil }

// GetGuaranteedResource returns a clone of the guaranteed resource for the queue.
func (sq *Queue) GetGuaranteedResource() *resources.Resource { _ = "STUB: not implemented"; return nil }

// GetMaxApps returns the maximum number of applications that can run in this queue.
func (sq *Queue) GetMaxApps() uint64 { _ = "STUB: not implemented"; return 0 }

// GetActualGuaranteedResource returns the actual (including parent) guaranteed resources for the queue.
func (sq *Queue) GetActualGuaranteedResource() *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

// GetPreemptableResource returns the actual (including parent) preemptable resources for the queue.
// Preemptable resource is nothing but the resources used above the guaranteed quota.
func (sq *Queue) GetPreemptableResource() *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

func (sq *Queue) GetPreemptionDelay() time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

// CheckSubmitAccess checks if the user has access to the queue to submit an application.
// The check is performed recursively: i.e. access to the parent allows access to this queue.
// This will check both submitACL and adminACL.
func (sq *Queue) CheckSubmitAccess(user security.UserGroup) bool {
	_ = "STUB: not implemented"
	return false
}

// recovery queue can never pass ACL checks

// CheckAdminAccess checks if the user has access to the queue to perform administrative actions.
// The check is performed recursively: i.e. access to the parent allows access to this queue.
func (sq *Queue) CheckAdminAccess(user security.UserGroup) bool {
	_ = "STUB: not implemented"
	return false
}

// GetPartitionQueueDAOInfo returns the queue hierarchy as an object for a REST call.
// Include is false, which means that returns the specified queue object, but does not return the children of the specified queue.
func (sq *Queue) GetPartitionQueueDAOInfo(include bool) dao.PartitionQueueDAOInfo {
	_ = "STUB: not implemented"
	return *new(dao.PartitionQueueDAOInfo)
}

// we have held the read lock so following method should not take lock again.

// GetPendingResource returns the pending resources for this queue.
func (sq *Queue) GetPendingResource() *resources.Resource { _ = "STUB: not implemented"; return nil }

// incPendingResource increments pending resource of this queue and its parents.
func (sq *Queue) incPendingResource(delta *resources.Resource) {
	_ = "STUB: not implemented"
	// update the parent
	return
}

// update this queue

// decPendingResource decrements pending resource of this queue and its parents.
func (sq *Queue) decPendingResource(delta *resources.Resource) { _ = "STUB: not implemented"; return }

// update the parent

// update this queue

// We should update the metrics before pruning the resource.
// For example:
// If we prune the resource first and the resource become nil after pruning,
// the metrics will not be updated with nil resource, this is not expected.

// AddApplication adds the application to the queue. All checks are assumed to have passed before we get here.
// No update of pending resource is needed as it should not have any requests yet.
// Replaces the existing application without further checks.
func (sq *Queue) AddApplication(app *Application) { _ = "STUB: not implemented"; return }

// RemoveApplication removes the app from the list of tracked applications. Make sure that the app
// is assigned to this queue and not removed yet.
// If not found this call is a noop
func (sq *Queue) RemoveApplication(app *Application) {
	_ = "STUB: not implemented"
	// clean up any outstanding pending resources
	return
}

// clean up the allocated resource

// clean up the allocated placeholder resource

// clean up preempting resources

func (sq *Queue) appExists(appID string) bool { _ = "STUB: not implemented"; return false }

// GetCopyOfApps gets a shallow copy of all non-completed apps holding the lock
func (sq *Queue) GetCopyOfApps() map[string]*Application { _ = "STUB: not implemented"; return nil }

// GetCopyOfChildren return a shallow copy of the child queue map.
// This is used by the partition manager to find all queues to clean however we can not
// guarantee that there is no new child added while we clean up since there is no overall
// lock on the scheduler. We'll need to test just before to make sure the parent is empty
func (sq *Queue) GetCopyOfChildren() map[string]*Queue { _ = "STUB: not implemented"; return nil }

// IsEmpty returns true if a queue is empty based on the following definition:
// A parent queue is empty when it has no children left
// A leaf queue is empty when there are no applications left
func (sq *Queue) IsEmpty() bool { _ = "STUB: not implemented"; return false }

// removeChildQueue removes a child queue from this queue.
// No checks are performed: if the child has been removed already it is a noop.
// This may only be called by the queue removal itself on the registered parent.
// Queue removal is always a bottom up action: leaves first then the parent.
func (sq *Queue) removeChildQueue(name string) { _ = "STUB: not implemented"; return }

// addChildQueue add a child queue to this queue.
// note: both child.isLeaf and child.isManaged must be already configured
func (sq *Queue) addChildQueue(child *Queue) error { _ = "STUB: not implemented"; return nil }

// no need to lock child as it is a new queue which cannot be accessed yet

// managed (configured) leaf queue can't use template

// try to use template if it is not nil

// don't override the template of non-leaf queue

// MarkQueueForRemoval marks the managed queue for removal from the system.
// This can be executed multiple times and is only effective the first time.
// This is a noop on an unmanaged queue.
func (sq *Queue) MarkQueueForRemoval() { _ = "STUB: not implemented"; return }

// Mark the managed queue for deletion: it is removed from the config let it drain.
// Also mark all the managed children for deletion.

func (sq *Queue) doRemoveQueue() { _ = "STUB: not implemented"; return }

// GetChildQueue returns a queue if the name exists in the child map as a key.
func (sq *Queue) GetChildQueue(name string) *Queue { _ = "STUB: not implemented"; return nil }

// RemoveQueue remove the queue from the structure.
// Since nothing is allocated there shouldn't be anything referencing this queue anymore.
// The real removal is the removal of the queue from the parent's child list.
// Use a read lock on this queue to prevent other changes but allow status checks etc.
func (sq *Queue) RemoveQueue() bool { _ = "STUB: not implemented"; return false }

// cannot remove a managed queue that is running

// cannot remove a queue that has children or applications assigned

// root is always managed and is the only queue with a nil parent: no need to guard

// IsLeafQueue returns true is the queue a leaf. Returns false for a parent queue.
func (sq *Queue) IsLeafQueue() bool { _ = "STUB: not implemented"; return false }

// IsManaged returns true for a managed queue. Returns false for a dynamic queue.
func (sq *Queue) IsManaged() bool { _ = "STUB: not implemented"; return false }

// test only
func (sq *Queue) isRoot() bool { _ = "STUB: not implemented"; return false }

// TryIncAllocatedResource increments the allocated resources for this queue (recursively).
// Guard against going over max resources if set
func (sq *Queue) TryIncAllocatedResource(alloc *resources.Resource) error {
	_ = "STUB: not implemented"
	// check this queue: failure stops checks if the allocation is not part of a node addition
	return nil
}

// check the parent: need to pass before updating

// only log the warning if we get to the leaf: otherwise we could spam the log with the same message
// each time we return from a recursive call. Worst case (hierarchy depth-1) times.

// all OK update this queue

// IncAllocatedResource increments the allocated resources for this queue (recursively). No queue limits are checked.
// In case any quota preemption already scheduled or any quota preemption delay is configured, set the same delay again
// so that any usage overflow over the max quota caused by alloc would be brought down when the delay expires.
func (sq *Queue) IncAllocatedResource(alloc *resources.Resource, isQuotaPreemptionEnabled bool) {
	_ = "STUB: not implemented"
	// fall through if nil
	return
}

// update parent

// update this queue

// Should apply quota preemption based on the config?

// Override the earlier set quota preemption time with the configured delay.
// Delay clock ticking from now.

// allocatedResFits adds the passed in resource to the allocatedResource of the queue and checks if it still fits in the
// queues' maximum. If the resource fits it returns true otherwise false.
// small helper method to access sq.maxResource+sq.allocatedResource and avoid Clone() call
func (sq *Queue) allocatedResFits(alloc *resources.Resource) bool {
	_ = "STUB: not implemented"
	return false

	// on the root we want to reject a new allocation if it asks for resources not registered
	// so do not use the "undefined" flag, also handles pruned max for root
}

// any other queue undefined is always good

// DecAllocatedResource decrement the allocated resources for this queue (recursively)
// Guard against going below zero resources.
func (sq *Queue) DecAllocatedResource(alloc *resources.Resource) error {
	_ = "STUB: not implemented"
	return nil
}

// check this queue: failure stops checks

// check the parent: need to pass before updating

// only log the warning if we get to the leaf: otherwise we spam the log with the same message
// each time we return from a recursive call. Worst case (hierarchy depth-1) times.

// all OK update the queue

// We should update the metrics before pruning the resource.
// For example:
// If we prune the resource first and the resource become nil after pruning,
// the metrics will not be updated with nil resource, this is not expected.

// small helper method to access sq.allocatedResource and avoid Clone() call
func (sq *Queue) resourceFitsAllocated(res *resources.Resource) bool {
	_ = "STUB: not implemented"
	return false
}

// IncPreemptingResource increments the preempting resources for this queue (recursively).
func (sq *Queue) IncPreemptingResource(alloc *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

// DecPreemptingResource decrements the preempting resources for this queue (recursively).
func (sq *Queue) DecPreemptingResource(alloc *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

// We should update the metrics before pruning the resource.
// For example:
// If we prune the resource first and the resource become nil after pruning,
// the metrics will not be updated with nil resource, this is not expected.

func (sq *Queue) IsPrioritySortEnabled() bool { _ = "STUB: not implemented"; return false }

// sortApplications returns a sorted shallow copy of the applications in the queue.
// Applications are sorted using the sorting type of the queue.
// Only applications with a pending resource request are considered.
// Lock free call all locks are taken when needed in called functions
// If withPlaceholdersOnly is true, then only applications with at least one placeholder allocation are considered.
func (sq *Queue) sortApplications(withPlaceholdersOnly bool) []*Application {
	_ = "STUB: not implemented"
	return nil
}

// sort applications based on the sorting policy

// sortQueues returns a sorted shallow copy of the queues for this parent queue.
// Only queues with a pending resource request are considered. The queues are sorted using the
// sorting type for the parent queue.
// Lock free call all locks are taken when needed in called functions
func (sq *Queue) sortQueues() []*Queue { _ = "STUB: not implemented"; return nil }

// Create a list of the queues with pending resources

// a stopped queue cannot be scheduled

// queue must have pending resources to be considered for scheduling

// Sort the queues

// getHeadRoom returns the headroom for the queue. This can never be more than the headroom for the parent.
// In case there are no nodes in a newly started cluster and no queues have a limit configured this call
// will return nil.
// NOTE: if a resource quantity is missing and a limit is defined the missing quantity will be seen as no limit.
func (sq *Queue) getHeadRoom() *resources.Resource { _ = "STUB: not implemented"; return nil }

// getMaxHeadRoom returns the maximum headRoom of a queue. The cluster size, which defines the root limit,
// is not relevant for this call. Contrary to the getHeadRoom call. This will return nil unless a limit is set.
// Used during scheduling in an auto-scaling cluster.
// NOTE: if a resource quantity is missing and a limit is defined the missing quantity will be seen as no limit.
func (sq *Queue) getMaxHeadRoom() *resources.Resource { _ = "STUB: not implemented"; return nil }

// internalHeadRoom does the real headroom calculation.
func (sq *Queue) internalHeadRoom(parentHeadRoom *resources.Resource) *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

// if we have no max set headroom is always the same as the parent

// calculate what we have left over after removing all allocation
// ignore unlimited resource types (ie the ones not defined in max)

// check the minimum of the two: parentHeadRoom is nil for root

// take the minimum value of *all* resource types defined

// GetMaxResource returns the max resource for the queue. The max resource should never be larger than the
// max resource of the parent. The root queue always has its limit set to the total cluster size (dynamic
// based on node registration)
// In case there are no nodes in a newly started cluster and no queues have a limit configured this call
// will return nil.
// NOTE: if a resource quantity is missing and a limit is defined the missing quantity will be seen as a limit of 0.
// When defining a limit you therefore should define all resource quantities.
func (sq *Queue) GetMaxResource() *resources.Resource {
	_ = "STUB: not implemented"
	// get the limit for the parent first and check against the queue's own
	return nil
}

func (sq *Queue) cloneMaxResource() *resources.Resource { _ = "STUB: not implemented"; return nil }

// GetFairMaxResource computes the fair max resources for a given queue.
// Starting with the root, descend down to the target queue allowing children to override Resource values .
// If the root includes an explicit 0 value for a Resource, do not include it in the accumulator and treat it as missing.
// If no children provide a maximum capacity override, the resulting value will be the value found on the Root.
// It is useful for fair-scheduling to allow a ratio to be produced representing the rough utilization % of a given queue.
func (sq *Queue) GetFairMaxResource() *resources.Resource { _ = "STUB: not implemented"; return nil }

func (sq *Queue) internalGetFairMaxResource(limit *resources.Resource) *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

// perform merge. child wins every resources collision

// GetMaxQueueSet returns the max resource for the queue. The max resource should never be larger than the
// max resource of the parent. The cluster size, which defines the root limit, is not relevant for this call.
// Contrary to the GetMaxResource call. This will return nil unless a limit is set.
// Used during scheduling in an auto-scaling cluster.
// NOTE: if a resource quantity is missing and a limit is defined the missing quantity will be seen as a limit of 0.
// When defining a limit you therefore should define all resource quantities.
func (sq *Queue) GetMaxQueueSet() *resources.Resource {
	_ = "STUB: not implemented"
	// get the limit for the parent first and check against the queue's own
	return nil
}

// internalGetMax does the real max calculation.
func (sq *Queue) internalGetMax(parentLimit *resources.Resource) *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

// no parent queue limit set, not even for root

// parent limit set, no queue limit return parent

// calculate the smallest value for each type

// SetMaxResource sets the max resource for the root queue. Called as part of adding or removing a node.
// Should only happen on the root, all other queues get it from the config via properties.
func (sq *Queue) SetMaxResource(max *resources.Resource) { _ = "STUB: not implemented"; return }

// canRunApp returns if the queue could run a new app for this queue (recursively).
// It takes into account allocatingAcceptedApps
func (sq *Queue) canRunApp(appID string) bool { _ = "STUB: not implemented"; return false }

// if we do not have a max set or this app is already tracked proceed

//nolint: gosec

// TryAllocate tries to allocate a pending requests. This only gets called if there is a pending request
// on this queue or its children. This is a depth first algorithm: descend into the depth of the queue
// tree first. Child queues are sorted based on the configured queue sortPolicy. Queues without pending
// resources are skipped.
// Applications are sorted based on the application sortPolicy. Applications without pending resources are skipped.
// Lock free call this all locks are taken when needed in called functions
func (sq *Queue) TryAllocate(iterator func() NodeIterator, fullIterator func() NodeIterator, getnode func(string) *Node, allowPreemption bool) *AllocationResult {
	_ = "STUB: not implemented"
	return nil

	// get the headroom
}

// process the apps (filters out app without pending requests)

// if the app is still in Accepted state we're allocating placeholders.
// we want to count these apps as running

// process the child queues (filters out queues without pending requests)

func (sq *Queue) TryQuotaPreemption() { _ = "STUB: not implemented"; return }

// fire preemption in a separate go routine to avoid blocking the quotapreemption loop
// no need to run quota preemption for sub-tree children when we quota preemption is running for parent queue

// TryPlaceholderAllocate tries to replace a placeholders with a real allocation.
// This only gets called if there is a pending request on this queue or its children.
// This is a depth first algorithm: descend into the depth of the queue tree first. Child queues are sorted based on
// the configured queue sortPolicy. Queues without pending resources are skipped.
// Applications are sorted based on the application sortPolicy. Applications without pending resources are skipped.
// Lock free call this all locks are taken when needed in called functions
func (sq *Queue) TryPlaceholderAllocate(iterator func() NodeIterator, getnode func(string) *Node) *AllocationResult {
	_ = "STUB: not implemented"
	return nil

	// process the apps (filters out app without pending requests)
}

// process the child queues (filters out queues without pending requests)

// GetOutstandingRequests builds a slice of pending allocation asks that fits into the queue's headroom.
// This method can only be called for the root of the queue hierarchy. Otherwise it returns nil.
func (sq *Queue) GetOutstandingRequests() []*Allocation { _ = "STUB: not implemented"; return nil }

func (sq *Queue) getOutStandingRequestsInternal(parentHeadroom *resources.Resource, total *[]*Allocation) *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

// accumulated resource usage of all collected asks on this level

// while calculating outstanding requests, we calculate all the requests that can fit into the queue's headroom,
// all these requests are qualified to trigger the up scaling.

// calculate the users' headroom

// TryReservedAllocate tries to allocate a reservation.
// This only gets called if there is a pending request on this queue or its children.
// This is a depth first algorithm: descend into the depth of the queue tree first. Child queues are sorted based on
// the configured queue sortPolicy. Queues without pending resources are skipped.
// Applications are currently NOT sorted and are iterated over in a random order.
// Lock free call this all locks are taken when needed in called functions
func (sq *Queue) TryReservedAllocate(iterator func() NodeIterator) *AllocationResult {
	_ = "STUB: not implemented"
	return nil

	// skip if it has no reservations
}

// get the headroom

// process the apps

// if the app is still in Accepted state we're allocating placeholders.
// we want to count these apps as running

// process the child queues (filters out queues that have no pending requests)

// GetReservedApps returns a shallow copy of the reserved app list
// locked to prevent race conditions from event updates
func (sq *Queue) GetReservedApps() map[string]int { _ = "STUB: not implemented"; return nil }

// increase the number of reservations for this app

// Reserve increments the number of reservations for the application adding it to the map if needed.
// No checks this is only called when a reservation is processed using the app stored in the queue.
func (sq *Queue) Reserve(appID string) { _ = "STUB: not implemented"; return }

// increase the number of reservations for this app

// UnReserve decrements the number of reservations for the application removing it to the map if all
// reservations are removed.
// No checks this is only called when a reservation is processed using the app stored in the queue.
func (sq *Queue) UnReserve(appID string, releases int) { _ = "STUB: not implemented"; return }

// make sure we cannot go below 0

// decrease the number of reservations for this app and cleanup

// getApplication return the Application based on the ID.
func (sq *Queue) GetApplication(appID string) *Application { _ = "STUB: not implemented"; return nil }

// GetQueueByAppID returns the queue that the application with the given appID belongs to
func (sq *Queue) GetQueueByAppID(appID string) *Queue { _ = "STUB: not implemented"; return nil }

// getSortType return the queue sort type.
func (sq *Queue) getSortType() policies.SortPolicy {
	_ = "STUB: not implemented"
	return *new(policies.SortPolicy)
}

// SupportTaskGroup returns true if the queue supports task groups.
// FIFO policy is required to support this.
// NOTE: this call does not make sense for a parent queue, and always returns false
func (sq *Queue) SupportTaskGroup() bool { _ = "STUB: not implemented"; return false }

// updateGuaranteedResourceMetrics updates guaranteed resource metrics.
func (sq *Queue) updateGuaranteedResourceMetrics() { _ = "STUB: not implemented"; return }

// updateMaxResourceMetrics updates max resource metrics.
func (sq *Queue) updateMaxResourceMetrics() { _ = "STUB: not implemented"; return }

// updateAllocatedResourceMetrics updates allocated resource metrics for all queue types.
func (sq *Queue) updateAllocatedResourceMetrics() { _ = "STUB: not implemented"; return }

// updatePendingResourceMetrics updates pending resource metrics for all queue types.
func (sq *Queue) updatePendingResourceMetrics() { _ = "STUB: not implemented"; return }

// updatePreemptingResourceMetrics updates preempting resource metrics for all queue types.
func (sq *Queue) updatePreemptingResourceMetrics() { _ = "STUB: not implemented"; return }

func (sq *Queue) updateMaxRunningAppsMetrics() { _ = "STUB: not implemented"; return }

func (sq *Queue) removeMetrics() { _ = "STUB: not implemented"; return }

func (sq *Queue) String() string { _ = "STUB: not implemented"; return "" }

// incRunningApps increments the number of running applications for this queue (recursively).
// Guarded against going over the max set. Combined with the decRunningApps guard against below zero
// this guard should allow self-heal.
func (sq *Queue) incRunningApps(appID string) { _ = "STUB: not implemented"; return }

// sanity check

// decRunningApps decrements the number of running applications for this queue (recursively).
// Guarded against going negative. Combined with the incRunningApps guard against below zero
// this guard should allow self-heal.
func (sq *Queue) decRunningApps() { _ = "STUB: not implemented"; return }

// sanity check

// setAllocatingAccepted tracks the application in accepted state that have placeholders allocated.
// These applications are considered "running" inside the queue for max running applications' enforcement.
// For this queue (recursively).
func (sq *Queue) setAllocatingAccepted(appID string) { _ = "STUB: not implemented"; return }

func (sq *Queue) GetPreemptionPolicy() policies.PreemptionPolicy {
	_ = "STUB: not implemented"
	return *new(policies.PreemptionPolicy)
}

// FindEligiblePreemptionVictims is used to locate tasks which may be preempted for the given ask.
// queuePath is the fully-qualified path of the queue where ask resides
// ask is the ask we are attempting to preempt for
// return is a map of potential victims keyed by queue path
func (sq *Queue) FindEligiblePreemptionVictims(queuePath string, ask *Allocation) map[string]*QueuePreemptionSnapshot {
	_ = "STUB: not implemented"
	return nil
}

// get the queue which acts as the fence boundary

// now, starting from the fence, we travel downward (going depth-first) to find victims of equal or lower priority

// this shouldn't happen

// create snapshot for ask or preemptor queue

// set the ask queue for all queues in the ask queue hierarchy

// walk the subtree contained within the preemption fence and collect potential victims organized by nodeID

// prune snapshots that cannot contribute victims:
// - leaf snapshots with no victims
// - non-leaf snapshots not on ask path or any victim path

// createPreemptionSnapshot is used to create a snapshot of the current queue's resource usage and potential preemption victims
func (sq *Queue) createPreemptionSnapshot(cache map[string]*QueuePreemptionSnapshot, askQueuePath string) *QueuePreemptionSnapshot {
	_ = "STUB: not implemented"
	return nil
}

// already built

func (sq *Queue) findEligiblePreemptionVictims(results map[string]*QueuePreemptionSnapshot, queuePath string, ask *Allocation, priorityMap map[string]int64, askPriority int64, fenced bool) {
	_ = "STUB: not implemented"
	return
}

// leaf queue, skip queue if preemption is disabled

// skip this queue if we are within guaranteed limits

// this queue cannot contribute victims; remove the just-created leaf snapshot

// walk allocations and select those that are equal or lower than current priority

// at least any one of the ask resource type should match with potential victim

// skip tasks which require a specific node

// skip placeholder tasks which are marked released

// skip allocs which have already been preempted

// if we have encountered a fence then all tasks are eligible for preemption
// otherwise the task is a candidate if its priority is less than or equal to the ask priority

// remove from potential victim list if there are no potential victims

// parent queue, walk child queues and evaluate

// we are evaluating a distinct subtree from the one containing the ask, so check policy to compute relative priority

// if the queue offset is greater than the ask priority, then none of the child subtasks may be preempted

// all tasks in subtree can be preempted, so mark fenced as true

// queue is not fenced, evaluate child by subtracting the offset from the ask when traversing downward

// retrieve candidate tasks from child queue

func prunePreemptionSnapshots(results map[string]*QueuePreemptionSnapshot, askQueuePath string) {
	_ = "STUB: not implemented"
	return
}

// Always keep ask queue path and its ancestor chain.

// Keep all leaf snapshots with victims and their ancestor chain.

// Remove all snapshots that are not on keep paths.

func (sq *Queue) findPreemptionFenceRoot(priorityMap map[string]int64, currentPriority int64, askResource *resources.Resource) *Queue {
	_ = "STUB: not implemented"
	return nil
}

// Return this queue as fence root if:
// 1. FencePreemptionPolicy is set
// 2. root queue
// 3. projected allocations (current usage + ask) reached or exceeded any configured max resource

func (sq *Queue) GetCurrentPriority() int32 { _ = "STUB: not implemented"; return 0 }

func (sq *Queue) getCurrentPriority() int32 { _ = "STUB: not implemented"; return 0 }

func (sq *Queue) GetPriorityPolicyAndOffset() (policies.PriorityPolicy, int32) {
	_ = "STUB: not implemented"
	return *new(policies.PriorityPolicy), 0
}

func priorityValueByPolicy(policy policies.PriorityPolicy, offset int32, priority int32) int32 {
	_ = "STUB: not implemented"
	// special case - if min, just use that
	return 0
}

// add offset to priority, checking for overflow/underflow

//nolint: gosec

func (sq *Queue) UpdateApplicationPriority(applicationID string, priority int32) {
	_ = "STUB: not implemented"
	return
}

func (sq *Queue) updateApplicationPriorityInternal(applicationID string, priority int32) int32 {
	_ = "STUB: not implemented"
	return 0
}

func (sq *Queue) UpdateQueuePriority(queueName string, priority int32) {
	_ = "STUB: not implemented"
	return
}

func (sq *Queue) updateQueuePriorityInternal(queueName string, priority int32) int32 {
	_ = "STUB: not implemented"
	return 0
}

func (sq *Queue) recalculatePriority() int32 { _ = "STUB: not implemented"; return 0 }

func (sq *Queue) GetMaxAppUnschedAskBackoff() uint64 { _ = "STUB: not implemented"; return 0 }

func (sq *Queue) GetBackoffDelay() time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}
