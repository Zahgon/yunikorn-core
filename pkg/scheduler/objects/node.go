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
	"github.com/apache/yunikorn-core/pkg/locking"
	schedEvt "github.com/apache/yunikorn-core/pkg/scheduler/objects/events"
	"github.com/apache/yunikorn-scheduler-interface/lib/go/si"
)

const (
	UnknownInstanceType = "UNKNOWN"
)

type Node struct {
	// Fields for fast access These fields are considered read only.
	// Values should only be set when creating a new node and never changed.
	NodeID    string
	Hostname  string
	Rackname  string
	Partition string

	// Private fields need protection
	attributes        map[string]string
	totalResource     *resources.Resource
	occupiedResource  *resources.Resource
	allocatedResource *resources.Resource
	availableResource *resources.Resource
	allocations       map[string]*Allocation
	schedulable       bool

	reservations map[string]*reservation // a map of reservations
	listeners    []NodeListener          // a list of node listeners
	nodeEvents   *schedEvt.NodeEvents

	locking.RWMutex
}

func NewNode(proto *si.NodeInfo) *Node {
	_ = "STUB: not implemented"
	// safeguard against panic
	return nil
}

// initialise available resources

func (sn *Node) String() string { _ = "STUB: not implemented"; return "" }

// Set the attributes and fast access fields.
// Unlocked call: should only be called on create or from test code
func (sn *Node) initializeAttribute(newAttributes map[string]string) {
	_ = "STUB: not implemented"
	return
}

// Avoid passing empty nodeAttributes in initializeAttribute

// Get an attribute by name. The most used attributes can be directly accessed via the
// fields: HostName, RackName and Partition.
// This is a lock free call. All attributes are considered read only
func (sn *Node) GetAttribute(key string) string { _ = "STUB: not implemented"; return "" }

func (sn *Node) GetAttributes() map[string]string { _ = "STUB: not implemented"; return nil }

// Get InstanceType of this node.
// This is a lock free call because all attributes are considered read only
func (sn *Node) GetInstanceType() string { _ = "STUB: not implemented"; return "" }

// GetReservationKeys Return an array of all reservation keys for the node.
// This will return an empty array if there are no reservations.
// Visible for tests
func (sn *Node) GetReservationKeys() []string { _ = "STUB: not implemented"; return nil }

func (sn *Node) GetCapacity() *resources.Resource { _ = "STUB: not implemented"; return nil }

// SetCapacity changes the node resource capacity and returns the resource delta.
// The delta is positive for an increased capacity and negative for a decrease.
func (sn *Node) SetCapacity(newCapacity *resources.Resource) *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

func (sn *Node) GetOccupiedResource() *resources.Resource { _ = "STUB: not implemented"; return nil }

func (sn *Node) UpdateAllocatedResource(delta *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

func (sn *Node) SetOccupiedResource(occupiedResource *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

// refresh node available resource based on the latest total, allocated and occupied resources.
// this call assumes the caller already acquires the lock.
func (sn *Node) refreshAvailableResource() { _ = "STUB: not implemented"; return }

// check if any quantity is negative: a nil resource is all 0's

// Return the allocation based on the allocationKey of the allocation.
// returns nil if the allocation is not found
func (sn *Node) GetAllocation(allocationKey string) *Allocation {
	_ = "STUB: not implemented"
	return nil
}

// GetYunikornAllocations returns a copy of Yunikorn allocations on this node
func (sn *Node) GetYunikornAllocations() []*Allocation { _ = "STUB: not implemented"; return nil }

// GetForeignAllocations returns a copy of non-Yunikorn allocations on this node
func (sn *Node) GetForeignAllocations() []*Allocation { _ = "STUB: not implemented"; return nil }

func (sn *Node) getAllocations(foreign bool) []*Allocation { _ = "STUB: not implemented"; return nil }

// Set the node to unschedulable.
// This will cause the node to be skipped during the scheduling cycle.
// Visible for testing only
func (sn *Node) SetSchedulable(schedulable bool) { _ = "STUB: not implemented"; return }

// Can this node be used in scheduling.
func (sn *Node) IsSchedulable() bool { _ = "STUB: not implemented"; return false }

// Get the allocated resource on this node.
func (sn *Node) GetAllocatedResource() *resources.Resource { _ = "STUB: not implemented"; return nil }

// Get the available resource on this node.
func (sn *Node) GetAvailableResource() *resources.Resource { _ = "STUB: not implemented"; return nil }

// GetFitInScoreForAvailableResource calculates a fit in score for "res" based on the current
// available resources, avoiding cloning. The caller must ensure that "res" cannot change while this method is running.
func (sn *Node) GetFitInScoreForAvailableResource(res *resources.Resource) float64 {
	_ = "STUB: not implemented"
	return 0
}

// Get the utilized resource on this node.
func (sn *Node) GetUtilizedResource() *resources.Resource { _ = "STUB: not implemented"; return nil }

// FitInNode checks if the request fits in the node.
// All resources types requested must match the resource types provided by the nodes.
// A request may ask for only a subset of the types, but the node must provide at least the
// resource types requested in a larger or equal quantity as requested.
func (sn *Node) FitInNode(resRequest *resources.Resource) bool {
	_ = "STUB: not implemented"
	return false
}

// Remove the allocation to the node.
// Returns nil if the allocation was not found and no changes are made. If the allocation
// is found the Allocation removed is returned. Used resources will decrease available
// will increase as per the allocation removed.
func (sn *Node) RemoveAllocation(allocationKey string) *Allocation {
	_ = "STUB: not implemented"
	return nil
}

// TryAddAllocation attempts to add the allocation to the node. Used resources will increase available will decrease.
// A nil Allocation makes no changes. Preempted resources must have been released already.
// Do a sanity check to make sure it still fits in the node and nothing has changed
func (sn *Node) TryAddAllocation(alloc *Allocation) bool { _ = "STUB: not implemented"; return false }

// AddAllocation adds the allocation to the node. Used resources will increase available will decrease.
// A nil Allocation makes no changes. Preempted resources must have been released already.
// Do a sanity check to make sure it still fits in the node and nothing has changed
func (sn *Node) AddAllocation(alloc *Allocation) { _ = "STUB: not implemented"; return }

// UpdateForeignAllocation updates a foreign allocation and re-calculates the available/occupied resources
func (sn *Node) UpdateForeignAllocation(alloc *Allocation) *Allocation {
	_ = "STUB: not implemented"
	return nil
}

func (sn *Node) addAllocationInternal(alloc *Allocation, force bool) bool {
	_ = "STUB: not implemented"
	return false
}

// check result to ensure we don't notify listeners unnecessarily

// check if this still fits: it might have changed since pre-check

// ReplaceAllocation replaces the placeholder with the real allocation on the node.
// The delta passed in is the difference in resource usage between placeholder and real allocation.
// It should always be a negative value or zero: it is a decrease in usage or no change
func (sn *Node) ReplaceAllocation(allocationKey string, replace *Allocation, delta *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

// The allocatedResource and availableResource should be updated in the same way

// CanAllocate checks if the proposed allocation fits in the available resources.
// If the proposed allocation does not fit false is returned.
func (sn *Node) CanAllocate(res *resources.Resource) bool { _ = "STUB: not implemented"; return false }

// Checking pre-conditions in the shim for an allocation.
func (sn *Node) preAllocateConditions(ask *Allocation) error { _ = "STUB: not implemented"; return nil }

// Checking pre-conditions in the shim for a reservation.
func (sn *Node) preReserveConditions(ask *Allocation) error { _ = "STUB: not implemented"; return nil }

// The pre conditions are implemented via plugins in the shim. If no plugins are implemented then
// the check will return true. If multiple plugins are implemented the first failure will stop the
// checks.
// The caller must thus not rely on all plugins being executed.
// This is a lock free call as it does not change the node and multiple predicate checks could be
// run at the same time.
func (sn *Node) preConditions(ask *Allocation, allocate bool) error {
	_ = "STUB: not implemented"
	// Check the predicates plugin (k8shim)
	return nil
}

// checking predicates

// running predicates failed

// all predicate plugins passed

// preAllocateCheck checks if the node should be considered as a possible node to allocate on.
// No updates are made this only performs a pre allocate checks
func (sn *Node) preAllocateCheck(res *resources.Resource, allocationKey string) bool {
	_ = "STUB: not implemented"
	// cannot allocate zero or negative resource
	return false
}

// check if the node is reserved for this app/alloc

// returns true/false based on if the request fits in what we have calculated

// IsReserved returns true if the node has been reserved for an allocation
func (sn *Node) IsReserved() bool { _ = "STUB: not implemented"; return false }

// isReservedForAllocation returns true if and only if the node has been reserved by this allocation
// NOTE: a return value of false does not mean the node is not reserved by a different allocation, use IsReserved
// to test if the node has any reservation.
func (sn *Node) isReservedForAllocation(key string) bool { _ = "STUB: not implemented"; return false }

// Reserve the node for this application and alloc combination.
// The reservation is checked against the node resources.
// If the reservation fails the function returns an error, if the reservation is made it returns nil.
func (sn *Node) Reserve(app *Application, ask *Allocation) error {
	_ = "STUB: not implemented"
	return nil
}

// this should really not happen just guard against panic either app or alloc are nil

// allow multiple required node reservations on the same node

// make sure all other reservations are for required nodes

// reservation must fit on the empty node

// reservation added successfully

// unReserve the node for this application and alloc combination
// If the reservation does not exist or alloc is nil it returns 0 for reservations removed,
// if the reservation is removed it returns 1.
func (sn *Node) unReserve(alloc *Allocation) int { _ = "STUB: not implemented"; return 0 }

// reservation was not found

// GetReservations returns all reservation made on this node
func (sn *Node) GetReservations() []*reservation { _ = "STUB: not implemented"; return nil }

// GetResourceUsageShares gets a map of name -> resource usages per type in shares (0 to 1). Can return NaN.
func (sn *Node) GetResourceUsageShares() map[string]float64 { _ = "STUB: not implemented"; return nil }

// no resources present, so no usage

func (sn *Node) AddListener(listener NodeListener) { _ = "STUB: not implemented"; return }

func (sn *Node) RemoveListener(listener NodeListener) { _ = "STUB: not implemented"; return }

// Notifies listeners of changes to this node. This method must not be called while locks are held.
func (sn *Node) notifyListeners() { _ = "STUB: not implemented"; return }

func (sn *Node) getListeners() []NodeListener { _ = "STUB: not implemented"; return nil }

func (sn *Node) SendNodeAddedEvent() { _ = "STUB: not implemented"; return }

func (sn *Node) SendNodeRemovedEvent() { _ = "STUB: not implemented"; return }
