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
	"sync"
	"time"

	"github.com/looplab/fsm"

	"github.com/apache/yunikorn-core/pkg/common/resources"
	"github.com/apache/yunikorn-core/pkg/common/security"
	"github.com/apache/yunikorn-core/pkg/handler"
	"github.com/apache/yunikorn-core/pkg/locking"
	"github.com/apache/yunikorn-core/pkg/log"
	schedEvt "github.com/apache/yunikorn-core/pkg/scheduler/objects/events"
	"github.com/apache/yunikorn-scheduler-interface/lib/go/si"
)

var (
	reservationDelay       = 2 * time.Second
	reservationWaitTimeout = 60 * time.Minute
	// Make it configurable
	completingTimeout         = 30 * time.Second
	terminatedTimeout         = 3 * 24 * time.Hour
	defaultPlaceholderTimeout = 15 * time.Minute
)
var initAppLogOnce sync.Once
var rateLimitedAppLog *log.RateLimitedLogger
var initReqNodeLogOnce sync.Once
var rateLimitedReqNodeLog *log.RateLimitedLogger

const (
	Soft string = "Soft"
	Hard string = "Hard"

	NotEnoughUserQuota  = "Not enough user quota"
	NotEnoughQueueQuota = "Not enough queue quota"
)

type PlaceholderData struct {
	TaskGroupName string
	Count         int64
	MinResource   *resources.Resource
	Replaced      int64
	TimedOut      int64
}

type StateLogEntry struct {
	Time             time.Time
	ApplicationState string
}

type Application struct {
	ApplicationID string            // application ID
	Partition     string            // partition Name
	tags          map[string]string // application tags used in scheduling

	// Private mutable fields need protection
	queuePath         string
	queue             *Queue                  // queue the application is running in
	pending           *resources.Resource     // pending resources from asks for the app
	reservations      map[string]*reservation // a map of reservations
	requests          map[string]*Allocation  // a map of allocations, pending or satisfied
	sortedRequests    sortedRequests          // list of requests pre-sorted
	user              security.UserGroup      // owner of the application
	allocatedResource *resources.Resource     // total allocated resources
	submissionTime    time.Time               // time application was submitted (based on the first ask)

	usedResource        *resources.TrackedResource // keep track of resource usage of the application
	preemptedResource   *resources.TrackedResource // keep track of preempted resource usage of the application
	placeholderResource *resources.TrackedResource // keep track of placeholder resource usage of the application

	maxAllocatedResource *resources.Resource         // max allocated resources
	allocatedPlaceholder *resources.Resource         // total allocated placeholder resources
	allocations          map[string]*Allocation      // list of all satisfied allocations
	placeholderAsk       *resources.Resource         // total placeholder request for the app (all task groups)
	stateMachine         *fsm.FSM                    // application state machine
	stateTimer           *time.Timer                 // timer for state time
	execTimeout          time.Duration               // execTimeout for the application run
	placeholderTimer     *time.Timer                 // placeholder replace timer
	gangSchedulingStyle  string                      // gang scheduling style can be hard (after timeout we fail the application), or soft (after timeeout we schedule it as a normal application)
	startTime            time.Time                   // the time that the application starts running. Default is zero.
	finishedTime         time.Time                   // the time of finishing this application. the default value is zero time
	rejectedMessage      string                      // If the application is rejected, save the rejected message
	stateLog             []*StateLogEntry            // state log for this application
	placeholderData      map[string]*PlaceholderData // track placeholder and gang related info
	askMaxPriority       int32                       // highest priority value of outstanding asks
	hasPlaceholderAlloc  bool                        // Whether there is at least one allocated placeholder
	runnableInQueue      bool                        // whether the application is runnable/schedulable in the queue. Default is true.
	runnableByUserLimit  bool                        // whether the application is runnable/schedulable based on user/group quota. Default is true.
	backoffDeadline      time.Time                   // no scheduling from this application until this deadline

	rmEventHandler        handler.EventHandler
	rmID                  string
	terminatedCallback    func(appID string)
	appEvents             *schedEvt.ApplicationEvents
	sendStateChangeEvents bool // whether to send state-change events or not (simplifies testing)

	locking.RWMutex
}

func NewApplication(siApp *si.AddApplicationRequest, ugi security.UserGroup, eventHandler handler.EventHandler, rmID string) *Application {
	_ = "STUB: not implemented"
	return nil
}

func (sa *Application) String() string { _ = "STUB: not implemented"; return "" }

func (sa *Application) SetState(state string) { _ = "STUB: not implemented"; return }

func (sa *Application) recordState(appState string) {
	_ = "STUB: not implemented"
	// lock not acquired here as it is already held during HandleApplicationEvent() / OnStateChange()
	return
}

func (sa *Application) GetStateLog() []*StateLogEntry { _ = "STUB: not implemented"; return nil }

// Set the reservation delay.
// Set when the cluster context is created to disable reservation.
func SetReservationDelay(delay time.Duration) { _ = "STUB: not implemented"; return }

// Return the current state or a checked specific state for the application.
// The state machine handles the locking.
func (sa *Application) CurrentState() string { _ = "STUB: not implemented"; return "" }

func (sa *Application) IsAccepted() bool { _ = "STUB: not implemented"; return false }

func (sa *Application) IsNew() bool { _ = "STUB: not implemented"; return false }

func (sa *Application) IsRunning() bool { _ = "STUB: not implemented"; return false }

func (sa *Application) IsCompleting() bool { _ = "STUB: not implemented"; return false }

func (sa *Application) IsCompleted() bool { _ = "STUB: not implemented"; return false }

func (sa *Application) IsRejected() bool { _ = "STUB: not implemented"; return false }

func (sa *Application) IsExpired() bool { _ = "STUB: not implemented"; return false }

func (sa *Application) IsFailing() bool { _ = "STUB: not implemented"; return false }

func (sa *Application) IsFailed() bool { _ = "STUB: not implemented"; return false }

func (sa *Application) IsResuming() bool { _ = "STUB: not implemented"; return false }

// HandleApplicationEvent handles the state event for the application.
// The application lock is expected to be held.
func (sa *Application) HandleApplicationEvent(event applicationEvent) error {
	_ = "STUB: not implemented"
	return nil
}

// handle the same state transition not nil error (limit of fsm).

// HandleApplicationEventWithInfo handles the state event for the application with associated info object.
// The application lock is expected to be held.
func (sa *Application) HandleApplicationEventWithInfo(event applicationEvent, eventInfo string) error {
	_ = "STUB: not implemented"
	return nil
}

// handle the same state transition not nil error (limit of fsm).

// OnStatChange every time the application enters a new state.
// It sends an event about the state change to the shim as an application update.
// The only state that does not generate an event is Rejected.
func (sa *Application) OnStateChange(event *fsm.Event, eventInfo string) {
	_ = "STUB: not implemented"
	return
}

// Set the state timer to make sure the application will not get stuck in a time-sensitive state too long.
// This prevents an app from not progressing to the next state if a timeout is required.
// Used for placeholder timeout and completion handling.
func (sa *Application) setStateTimer(timeout time.Duration, currentState string, event applicationEvent) {
	_ = "STUB: not implemented"
	return
}

func (sa *Application) timeoutStateTimer(expectedState string, event applicationEvent) func() {
	_ = "STUB: not implemented"
	return nil
}

// make sure we are still in the right state
// we could have been failed or something might have happened while waiting for a lock

// if the app is completing, but there are placeholders left, first do the cleanup

// skip over the allocations that are already marked for release

// nolint: errcheck

// Clear the state timer. If the application has progressed out of a time-sensitive state we need to stop the timer and
// clean up. Called when transitioning from Completed to Completing or when expiring an application.
func (sa *Application) clearStateTimer() { _ = "STUB: not implemented"; return }

func (sa *Application) initPlaceholderTimer() { _ = "STUB: not implemented"; return }

func (sa *Application) clearPlaceholderTimer() { _ = "STUB: not implemented"; return }

// timeoutPlaceholderProcessing cleans up all placeholder asks and allocations that are not used after the timeout.
// If the application has started processing, Running state or further, the application keeps on processing without
// being able to use the placeholders.
// If the application is in New or Accepted state we clean up and take followup action based on the gang scheduling
// style.
func (sa *Application) timeoutPlaceholderProcessing() { _ = "STUB: not implemented"; return }

// Case 1: if all app's placeholders are allocated, only part of them gets replaced, just delete the remaining placeholders

// skip over the allocations that are already marked for release, they will be replaced soon

// trigger the release of the placeholders: accounting updates when the release is done

// Case 2: in every other case progress the application, and notify the context about the expired placeholders
// change the status of the app based on gang style: soft resume normal allocations, hard fail the app

// all allocations are placeholders release them all

// get all open requests and remove them all filter out already allocated as they are already released

// trigger the release of the allocated placeholders: accounting updates when the release is done

// trigger the release of the pending placeholders: accounting has been done

// GetReservations returns an array of all reservation keys for the application.
// This will return an empty array if there are no reservations.
// Visible for tests
func (sa *Application) GetReservations() []string { _ = "STUB: not implemented"; return nil }

// GetAllocationAsk returns the allocation alloc for the key, nil if not found
func (sa *Application) GetAllocationAsk(allocationKey string) *Allocation {
	_ = "STUB: not implemented"
	return nil
}

// GetAllocatedResource returns the currently allocated resources for this application
func (sa *Application) GetAllocatedResource() *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

// GetMaxAllocatedResource returns the peak of the allocated resources for this application
func (sa *Application) GetMaxAllocatedResource() *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

// GetPlaceholderResource returns the currently allocated placeholder resources for this application
func (sa *Application) GetPlaceholderResource() *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

// GetPlaceholderAsk returns the total placeholder resource request for this application
// Is only set on app creation and used when app is added to a queue
func (sa *Application) GetPlaceholderAsk() *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

// Return the pending resources for this application
func (sa *Application) GetPendingResource() *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

// RemoveAllocationAsk removes one or more allocation asks from this application.
// This also removes any reservations that are linked to the allocations.
// The return value is the number of reservations released
func (sa *Application) RemoveAllocationAsk(allocKey string) int {
	_ = "STUB: not implemented"
	return 0
}

// unlocked version of the allocation ask removal
func (sa *Application) removeAsksInternal(allocKey string, detail si.EventRecord_ChangeDetail) int {
	_ = "STUB: not implemented"
	// shortcut no need to do anything
	return 0
}

// when allocation key is not specified, cleanup all allocations

// cleanup all reservations

// clean up the queue reservation

// Cleanup total pending resource

// cleanup the reservation for this allocation

// clean up the queue reservation

// clean up the queue pending resources

// Check if we need to change state based on the removal:
// 1) if pending is zero (no more asks left)
// 2) if confirmed allocations is zero (no real tasks running)
// Change the state to completing.
// When the resource trackers are zero we should not expect anything to come in later.

// Add an allocation ask to this application
// If the ask already exist update the existing info
func (sa *Application) AddAllocationAsk(ask *Allocation) error {
	_ = "STUB: not implemented"
	return nil
}

// Check if we need to change state based on the ask added, there are two cases:
// 1) first ask added on a new app: state is New
// 2) all asks and allocation have been removed: state is Completing
// Move the state and get it scheduling (again)

// Update total pending resource

// UpdateAllocationResources updates the app, queue, and user tracker with deltas for an allocation.
// If an existing allocation cannot be found or alloc is invalid, an error is returned.
func (sa *Application) UpdateAllocationResources(alloc *Allocation, isQuotaPreemptionEnabled bool) error {
	_ = "STUB: not implemented"
	return nil
}

// update allocated resources

// update user usage

// update pending resources

// update the allocation itself

// Add the ask when a node allocation is recovered.
// Safeguarded against a nil but the recovery generates the ask and should never be nil.
func (sa *Application) RecoverAllocationAsk(alloc *Allocation) { _ = "STUB: not implemented"; return }

// progress the application from New to Accepted.

func (sa *Application) addAllocationAskInternal(ask *Allocation) { _ = "STUB: not implemented"; return }

// update app priority

func (sa *Application) AllocateAsk(allocKey string) (*resources.Resource, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (sa *Application) DeallocateAsk(allocKey string) (*resources.Resource, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (sa *Application) allocateAsk(ask *Allocation) (*resources.Resource, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// recalculate downward

// update the pending of the queue with the same delta

func (sa *Application) deallocateAsk(ask *Allocation) (*resources.Resource, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// increase app priority

// update the pending of the queue with the same delta

// HasReserved returns true if the application has any reservations.
func (sa *Application) HasReserved() bool { _ = "STUB: not implemented"; return false }

// NodeReservedForAsk returns the nodeID that has been reserved by the application for the ask
// An empty nodeID means the ask is not reserved. An empty askKey is never reserved.
func (sa *Application) NodeReservedForAsk(askKey string) string {
	_ = "STUB: not implemented"
	return ""
}

// Reserve the application for this node and alloc combination.
// If the reservation fails the function returns false, if the reservation is made it returns true.
// If the node and alloc combination was already reserved for the application this is a noop and returns true.
func (sa *Application) Reserve(node *Node, ask *Allocation) error {
	_ = "STUB: not implemented"
	return nil
}

// reserveInternal is the unlocked version for Reserve that really does the work.
// Must only be called while holding the application lock.
func (sa *Application) reserveInternal(node *Node, ask *Allocation) error {
	_ = "STUB: not implemented"
	return nil
}

// create the reservation (includes nil checks)

// the alloc should not have reserved a node yet: do not allow multiple nodes to be reserved

// check if we can reserve the node before reserving on the app

// UnReserve the application for this node and alloc combination.
// If the reservation does not exist it returns 0 for reservations removed, if the reservation is removed it returns 1.
// The error is set if the reservation key cannot be removed from the app or node.
func (sa *Application) UnReserve(node *Node, ask *Allocation) int {
	_ = "STUB: not implemented"
	return 0
}

// Unlocked version for UnReserve that really does the work.
// This is idempotent and will not fail
// Must only be called while holding the application lock.
func (sa *Application) unReserveInternal(reserve *reservation) int {
	_ = "STUB: not implemented"
	// this should not happen
	return 0
}

// unReserve the node before removing from the app

// if the unreserve worked on the node check the app

// worked on the node means either found or not but no error, log difference here

// reservation was not found

// canAllocationReserve Check if the allocation has already been reserved. An alloc can never reserve more than one node.
// No locking must be called while holding the lock
func (sa *Application) canAllocationReserve(alloc *Allocation) error {
	_ = "STUB: not implemented"
	return nil
}

func (sa *Application) getOutstandingRequests(headRoom *resources.Resource, userHeadRoom *resources.Resource, total *[]*Allocation) *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

// ignore nil checks resource function calls are nil safe

// if headroom is still enough for the resources

// canReplace returns true if there is a placeholder for the task group available for the request.
// False for all other cases. Placeholder replacements are handled separately from normal allocations.
func (sa *Application) canReplace(request *Allocation) bool {
	_ = "STUB: not implemented"
	// a placeholder or a request without task group can never replace a placeholder
	return false
}

// get the tracked placeholder data and check if there are still placeholder that can be replaced

// tryAllocate will perform a regular allocation of a pending request, includes placeholders.
func (sa *Application) tryAllocate(headRoom *resources.Resource, allowPreemption bool, preemptionDelay time.Duration, preemptAttemptsRemaining *int, nodeIterator func() NodeIterator, fullNodeIterator func() NodeIterator, getNodeFn func(string) *Node) *AllocationResult {
	_ = "STUB: not implemented"
	return nil
}

// calculate the users' headroom, includes group check which requires the applicationID

// get all the requests from the app sorted in order

// check if there is a replacement possible

// check if this fits in the users' headroom first, if that fits check the queues' headroom
// NOTE: preemption most likely will not help in this case. The chance that preemption helps is mall
// as the preempted allocation must be for the same user in a different queue in the hierarchy...

// error message MUST be constant!

// resource must fit in headroom otherwise skip the request (unless preemption could help)

// attempt preemption

// preemption occurred, and possibly reservation

// error message MUST be constant!

// does request have any constraint to run on specific node?

// it did not allocate or reserve: should only happen if the node is not registered yet
// just continue with the next request

// have a candidate return it

// no nodes qualify, attempt preemption

// preemption occurred, and possibly reservation

// no requests fit, skip to next app

// tryRequiredNode tries to place the allocation in the specific node that is set as the required node in the allocation.
// The first time the allocation is seen it will try to make the allocation on the node. If that does not work it will
// always trigger the reservation of the node.
func (sa *Application) tryRequiredNode(request *Allocation, getNodeFn func(string) *Node) *AllocationResult {
	_ = "STUB: not implemented"
	return nil
}

// the iterator might not have the node we need as it could be reserved, or we have not added it yet

// Are there any reservations on this node that does not specifically require this node?
// Cancel any reservations to make room for the allocations that require the node

// now try the request, we don't care about predicate error messages here
//nolint:errcheck

// check if the node was reserved and we allocated after a release

// if this ask was already reserved we should not have deleted any reservations
// we also do not need to send back a reservation result and just return nil to check the next ask

// cancelReservations will cancel all non required node reservations for a node. The list of reservations passed in is
// a copy of all reservations of a single node. This is called during the required node allocation cycle only.
// The returned int value is used to update the partition counter of active reservations.
func (sa *Application) cancelReservations(reservations []*reservation) int {
	_ = "STUB: not implemented"
	return 0

	// un reserve all the apps that were reserved on the node
}

// cleanup if the reservation does not have this node as a requirement

// tryPlaceholderAllocate tries to replace a placeholder that is allocated with a real allocation
//
//nolint:funlen
func (sa *Application) tryPlaceholderAllocate(nodeIterator func() NodeIterator, getNodeFn func(string) *Node) *AllocationResult {
	_ = "STUB: not implemented"
	return nil

	// nothing to do if we have no placeholders allocated
}

// keep the first fits for later

// get all the requests from the app sorted in order

// skip placeholders they follow standard allocation
// this should also be part of a task group just make sure it is

// walk over the placeholders, allow for processing all as we can have multiple task groups

// we could have already released preempted this placeholder and are waiting for the shim to confirm
// and check that we have the correct task group before trying to swap

// before we check anything we need to check the resources equality

// Any negative value in the delta means that at least one of the requested resource in the real
// allocation is larger than the placeholder. We need to cancel this placeholder and check the next
// placeholder. This should trigger the removal of all the placeholder that are part of this task group.
// All placeholders in the same task group are always the same size.

// release the placeholder and tell the RM

// placeholder is the same or larger continue processing and difference is handled when the placeholder
// is swapped with the real one.

// got the node run same checks as for reservation (all but fits)
// resource usage should not change anyway between placeholder and real one at this point

// double link to make it easier to find
// alloc (the real one) releases points to the placeholder in the releases list

// placeholder point to the real one in the releases list

// mark placeholder as released

// revert: allocate ask

// revert: double link to make it easier to find
// alloc (the real one) releases points to the placeholder in the releases list

// revert: placeholder point to the real one in the releases list

// bind node here so it will be handled properly upon replacement

// cannot allocate if the iterator is not giving us any schedulable nodes

// we checked all placeholders and asks nothing worked as yet
// pick the first fit and try all nodes if that fails give up

// skip the node if conditions can not be satisfied

// update just the node to make sure we keep its spot
// no queue update as we're releasing the placeholder and are just temp over the size

// unwind node allocation

// allocation worked: on a non placeholder node update resultType and return
// double link to make it easier to find
// alloc (the real one) releases points to the placeholder in the releases list

// placeholder point to the real one in the releases list

// mark placeholder as released

// revert: node allocation

// revert: allocate ask

// revert: double link to make it easier to find
// alloc (the real one) releases points to the placeholder in the releases list

// revert: placeholder point to the real one in the releases list

// bind node here so it will be handled properly upon replacement

// still nothing worked give up and hope the next round works

// check ask against both user headRoom and queue headRoom
func (sa *Application) checkHeadRooms(ask *Allocation, userHeadroom *resources.Resource, headRoom *resources.Resource) bool {
	_ = "STUB: not implemented"
	// check if this fits in the users' headroom first, if that fits check the queues' headroom
	return false
}

// tryReservedAllocate tries allocating an outstanding reservation
func (sa *Application) tryReservedAllocate(headRoom *resources.Resource, nodeIterator func() NodeIterator) *AllocationResult {
	_ = "STUB: not implemented"
	return nil

	// calculate the users' headroom, includes group check which requires the applicationID
}

// process all outstanding reservations and pick the first one that fits

// sanity check and cleanup if needed

// if the ask was not found we need to construct one to unreserve

// remove the reservation as this should not be reserved

// Cancel the reservation after wait time expires

// Has wait time reached?

// Do we need a specific node?

// try preemption and see if we can free up resource

// check allocation possibility
// we don't care about predicate error messages here
//nolint:errcheck

// allocation worked fix the resultType and return

// try this on all other nodes

// Other nodes cannot be tried if a required node is requested

// have a candidate return it, including the node that was reserved

func (sa *Application) tryPreemption(headRoom *resources.Resource, preemptionDelay time.Duration, preemptionAttemptsRemaining *int, ask *Allocation, iterator NodeIterator, nodesTried bool) (*AllocationResult, bool) {
	_ = "STUB: not implemented"
	return nil, false
}

// validate prerequisites for preemption of an ask and mark ask for preemption if successful

// track time spent trying preemption

// attempt preemption

// tryNodesNoReserve tries all the nodes for a reserved request that have not been tried yet.
// This should never result in a reservation as the allocation is already reserved
func (sa *Application) tryNodesNoReserve(ask *Allocation, iterator NodeIterator, reservedNode string) *AllocationResult {
	_ = "STUB: not implemented"
	return nil
}

// skip over the node if the resource does not fit the node or this is the reserved node.

// we don't care about predicate error messages here
//nolint:errcheck
// allocation worked: update resultType and return

// Try all the nodes for a request. The resultType is an allocation or reservation of a node.
// New allocations can only be reserved after a delay.
func (sa *Application) tryNodes(ask *Allocation, iterator NodeIterator) *AllocationResult {
	_ = "STUB: not implemented"
	return nil
}

// check if the alloc is reserved or not

// skip the node if the node is not schedulable

// skip over the node if the resource does not fit the node at all.

// allocation worked so return

// check if the alloc had a reservation: if it has set the resultType and return

// we have a different node reserved for this alloc

// NOTE: this is a safeguard as reserved nodes should never be part of the iterator

// nothing reserved just return this as a normal alloc

// nothing allocated should we look at a reservation?

// Record the best node so-far to reserve

// we have not allocated yet, check if we should reserve
// NOTE: the node should not be reserved as the iterator filters them but we do not lock the nodes

// skip the node if conditions can not be satisfied

// return reservation allocation and mark it as a reservation

// ask does not fit, skip to next ask

// tryNode tries allocating on one specific node
func (sa *Application) tryNode(node *Node, ask *Allocation) (*AllocationResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// create the key for the reservation

// skip schedule onto node

// skip the node if conditions can not be satisfied

// everything OK really allocate

// revert the node update

// mark this alloc as allocated

// all is OK, last update for the app

func (sa *Application) GetQueuePath() string { _ = "STUB: not implemented"; return "" }

func (sa *Application) GetQueue() *Queue { _ = "STUB: not implemented"; return nil }

// Set the leaf queue the application runs in. The queue will be created when the app is added to the partition.
// The queue name is set to what the placement rule returned.
func (sa *Application) SetQueuePath(queuePath string) { _ = "STUB: not implemented"; return }

// Set the leaf queue the application runs in.
func (sa *Application) SetQueue(queue *Queue) { _ = "STUB: not implemented"; return }

// here we can make sure the queue is not empty

// remove the leaf queue the application runs in, used when completing the app
func (sa *Application) UnSetQueue() { _ = "STUB: not implemented"; return }

func (sa *Application) StartTime() time.Time { _ = "STUB: not implemented"; return *new(time.Time) }

func (sa *Application) FinishedTime() time.Time { _ = "STUB: not implemented"; return *new(time.Time) }

// get a copy of all allocations of the application
func (sa *Application) GetAllAllocations() []*Allocation { _ = "STUB: not implemented"; return nil }

// get a copy of all placeholder allocations of the application
// No locking must be called while holding the lock
func (sa *Application) getPlaceholderAllocations() []*Allocation {
	_ = "STUB: not implemented"
	return nil
}

// GetAllRequests returns a copy of all requests of the application
func (sa *Application) GetAllRequests() []*Allocation { _ = "STUB: not implemented"; return nil }

func (sa *Application) getAllRequestsInternal() []*Allocation {
	_ = "STUB: not implemented"
	return nil
}

// Add a new Allocation to the application
func (sa *Application) AddAllocation(alloc *Allocation) { _ = "STUB: not implemented"; return }

// Add the Allocation to the application
// No locking must be called while holding the lock
func (sa *Application) addAllocationInternal(allocType AllocationResultType, alloc *Allocation) {
	_ = "STUB: not implemented"
	// placeholder allocations do not progress the state of the app and are tracked in a separate total
	return
}

// when we have the first placeholder allocation start the placeholder timer.
// It will start to use the resources only after the first allocation, so we will count the time from this point.
// Also this is the first stable point on the placeholder handling, what is easy to explain and troubleshoot
// If we would start it when we just try to allocate, that is something very unstable, and we don't really have any
// impact on what is happening until this point

// User resource usage needs to be updated even during resource allocation happen for ph's itself even though state change would happen only after all ph allocation completes.

// If there are no more placeholder to allocate we should move state

// skip the state change if this is the first replacement allocation as we have done that change
// already when the last placeholder was allocated
// special case COMPLETING: gang with only one placeholder moves to COMPLETING and causes orphaned
// allocations

// progress the state based on where we are, we should never fail in this case
// keep track of a failure in log.

// Increase user resource usage
// No locking must be called while holding the lock
func (sa *Application) incUserResourceUsage(resource *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

// Decrease user resource usage
// No locking must be called while holding the lock
func (sa *Application) decUserResourceUsage(resource *resources.Resource, removeApp bool) {
	_ = "STUB: not implemented"
	return
}

// Track used and preempted resources
func (sa *Application) trackCompletedResource(info *Allocation) { _ = "STUB: not implemented"; return }

// When the resource allocated with this allocation is to be removed,
// have the usedResource to aggregate the resource used by this allocation
func (sa *Application) updateUsedResource(info *Allocation) { _ = "STUB: not implemented"; return }

// When the placeholder allocated with this allocation is to be removed,
// have the placeholderResource to aggregate the resource used by this allocation
func (sa *Application) updatePlaceholderResource(info *Allocation) {
	_ = "STUB: not implemented"
	return
}

// When the resource allocated with this allocation is to be preempted,
// have the preemptedResource to aggregate the resource used by this allocation
func (sa *Application) updatePreemptedResource(info *Allocation) { _ = "STUB: not implemented"; return }

// ReplaceAllocation removes the placeholder from the allocation list and replaces it with the real allocation.
// If no replacing allocation is linked to the placeholder it will still be removed from the application.
// Queue and Node objects are updated by the caller.
func (sa *Application) ReplaceAllocation(allocationKey string) *Allocation {
	_ = "STUB: not implemented"
	return nil

	// remove the placeholder that was just confirmed by the shim
}

// this has already been replaced, or it is a duplicate message from the shim just ignore

// ph is the placeholder, the releases entry points to the real allocation we need to swap in

// update the replacing allocation
// we double linked the real and placeholder allocation

// order is important: clean up the allocation after adding it to the app
// we need the original Replaced allocation resultType.

// RemoveAllocation removes the Allocation from the application.
// Return the allocation that was removed or nil if not found.
func (sa *Application) RemoveAllocation(allocationKey string, releaseType si.TerminationType) *Allocation {
	_ = "STUB: not implemented"
	return nil
}

// removeAllocationInternal removes the Allocation from the application.
// Returns the allocation that was removed or nil if not found.
// No locking must be called while holding the application lock.
func (sa *Application) removeAllocationInternal(allocationKey string, releaseType si.TerminationType) *Allocation {
	_ = "STUB: not implemented"
	return nil
}

// When app has the allocation, update map, and update allocated resource of the app

// update correct allocation tracker

// make sure we account for the placeholders being removed in the tracking data
// update based on termination type: everything is counted as a timeout except for a real replace

// as and when every ph gets removed (for replacement), resource usage would be reduced.
// When real allocation happens as part of replacement, usage would be increased again with real alloc resource

// if all the placeholders are replaced, clear the placeholder timer

// Aggregate the resources used by this alloc to the application's resource tracker

// Aggregate the resources used by this alloc to the application's resource tracker

// When the resource trackers are zero we should not expect anything to come in later.

func (sa *Application) updateAskMaxPriority() { _ = "STUB: not implemented"; return }

func (sa *Application) hasZeroAllocations() bool { _ = "STUB: not implemented"; return false }

// RemoveAllAllocations removes all allocations from the application.
// All allocations that have been removed are returned.
func (sa *Application) RemoveAllAllocations() []*Allocation { _ = "STUB: not implemented"; return nil }

// update placeholder tracking data

// Aggregate the resources used by this alloc to the application's user resource tracker

// if an app doesn't have any allocations and the user doesn't have other applications,
// the user tracker is nonexistent. We don't want to decrease resource usage in this case.

// cleanup allocated resource for app (placeholders and normal)

// When the resource trackers are zero we should not expect anything to come in later.

// RejectApplication rejects this application.
func (sa *Application) RejectApplication(rejectedMessage string) error {
	_ = "STUB: not implemented"
	return nil
}

// FailApplication fails this application.
func (sa *Application) FailApplication(failureMessage string) error {
	_ = "STUB: not implemented"
	return nil
}

// get a copy of the user details for the application
func (sa *Application) GetUser() security.UserGroup {
	_ = "STUB: not implemented"
	return *new(security.UserGroup)
}

// Get a tag from the application
// Note: tags are not case sensitive
func (sa *Application) GetTag(tag string) string { _ = "STUB: not implemented"; return "" }

func (sa *Application) IsCreateForced() bool { _ = "STUB: not implemented"; return false }

func (sa *Application) SetTerminatedCallback(callback func(appID string)) {
	_ = "STUB: not implemented"
	return
}

func (sa *Application) executeTerminatedCallback() { _ = "STUB: not implemented"; return }

// notifyRMAllocationReleased send an allocation release event to the RM to if the event handler is configured
// and at least one allocation has been released.
// No locking must be called while holding the lock
func (sa *Application) notifyRMAllocationReleased(released []*Allocation, terminationType si.TerminationType, message string) {
	_ = "STUB: not implemented"
	// only generate event if needed
	return
}

// Wait from channel

func (sa *Application) IsAllocationAssignedToApp(alloc *Allocation) bool {
	_ = "STUB: not implemented"
	return false
}

func (sa *Application) GetRejectedMessage() string { _ = "STUB: not implemented"; return "" }

func (sa *Application) addPlaceholderData(ask *Allocation) { _ = "STUB: not implemented"; return }

func (sa *Application) GetAllPlaceholderData() []*PlaceholderData {
	_ = "STUB: not implemented"
	return nil
}

func (sa *Application) GetAskMaxPriority() int32 { _ = "STUB: not implemented"; return 0 }

func (sa *Application) cleanupAsks() { _ = "STUB: not implemented"; return }

func (sa *Application) cleanupTrackedResource() { _ = "STUB: not implemented"; return }

// GetApplicationSummary locked version to get the application summary
// Exposed for test only
func (sa *Application) GetApplicationSummary(rmID string) *ApplicationSummary {
	_ = "STUB: not implemented"
	return nil
}

func (sa *Application) getApplicationSummary(rmID string) *ApplicationSummary {
	_ = "STUB: not implemented"
	return nil
}

// LogAppSummary log the summary details for the application if it has run at any point in time.
// The application summary only contains correct data when the application is in the Completed state.
// Logging the data in any other state will show incomplete or inconsistent data.
// After the data is logged the objects are cleaned up to lower overhead of Completed application tracking.
func (sa *Application) LogAppSummary(rmID string) { _ = "STUB: not implemented"; return }

// GetTrackedDAOMap returns the tracked resources type specified in which as a DAO similar to the normal resources.
func (sa *Application) GetTrackedDAOMap(which string) map[string]map[string]int64 {
	_ = "STUB: not implemented"
	return nil
}

func (sa *Application) HasPlaceholderAllocation() bool { _ = "STUB: not implemented"; return false }

// SetCompletingTimeout should be used for testing only.
func SetCompletingTimeout(duration time.Duration) { _ = "STUB: not implemented"; return }

// SetTimedOutPlaceholder should be used for testing only.
func (sa *Application) SetTimedOutPlaceholder(taskGroupName string, timedOut int64) {
	_ = "STUB: not implemented"
	return
}

// getRateLimitedAppLog lazy initializes the application logger the first time is needed.
func getRateLimitedAppLog() *log.RateLimitedLogger { _ = "STUB: not implemented"; return nil }

func (sa *Application) updateRunnableStatus(runnableInQueue, runnableByUserLimit bool) {
	_ = "STUB: not implemented"
	return
}

// GetGuaranteedResource returns the guaranteed resource that is set in the application tags
func (sa *Application) GetGuaranteedResource() *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

// GetMaxResource returns the max resource that is set in the application tags
func (sa *Application) GetMaxResource() *resources.Resource { _ = "STUB: not implemented"; return nil }

// GetMaxApps returns the max apps that is set in the application tags
func (sa *Application) GetMaxApps() uint64 { _ = "STUB: not implemented"; return 0 }

func (sa *Application) getUint64Tag(tag string) uint64 { _ = "STUB: not implemented"; return 0 }

func (sa *Application) getResourceFromTags(tag string) *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

func (sa *Application) GetSubmissionTime() time.Time {
	_ = "STUB: not implemented"
	return *new(time.Time)
}

func (sa *Application) GetBackoffDeadline() time.Time {
	_ = "STUB: not implemented"
	return *new(time.Time)
}

// SetBackoffDeadline sets the backoff deadline. Only used for testing.
func (sa *Application) SetBackoffDeadline(deadline time.Time) { _ = "STUB: not implemented"; return }
