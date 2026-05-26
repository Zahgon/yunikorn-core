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
	"github.com/apache/yunikorn-core/pkg/locking"
	schedEvt "github.com/apache/yunikorn-core/pkg/scheduler/objects/events"
	"github.com/apache/yunikorn-scheduler-interface/lib/go/si"
)

type Allocation struct {
	// Read-only fields
	allocationKey     string
	applicationID     string
	taskGroupName     string    // task group this allocation belongs to
	placeholder       bool      // is this a placeholder allocation
	createTime        time.Time // the time this allocation was created (used in reservations)
	priority          int32
	requiredNode      string
	allowPreemptSelf  bool
	allowPreemptOther bool
	originator        bool
	tags              map[string]string
	foreign           bool
	preemptable       bool

	// Mutable fields which need protection
	allocated            bool
	allocLog             map[string]*AllocationLogEntry
	preemptionTriggered  bool
	preemptCheckTime     time.Time
	schedulingAttempted  bool // whether scheduler core has tried to schedule this allocation
	scaleUpTriggered     bool // whether this allocation has triggered autoscaling or not
	allocatedResource    *resources.Resource
	askEvents            *schedEvt.AskEvents
	userQuotaCheckFailed bool
	headroomCheckFailed  bool

	// Fields used once an allocation is bound
	nodeID                string      // the node this allocation is bound to
	bindTime              time.Time   // the time this allocation was bound to a node
	placeholderUsed       bool        // whether a placeholder was used for this allocation
	placeholderCreateTime time.Time   // the time the placeholder was created, if any
	released              bool        // whether this allocation has been released (for placeholders)
	release               *Allocation // placeholder to be released for this allocation
	preempted             bool        // whether this allocation has been marked for preemption
	instType              string      // the instance type of the node at the time this allocation was bound

	locking.RWMutex
}

type AllocationLogEntry struct {
	Message        string
	LastOccurrence time.Time
	Count          int32
}

// NewAllocationFromSI Create a new Allocation which has already been placed on a node, populating it with info from
// the SI Allocation object. If the input object is invalid, nil is returned.
func NewAllocationFromSI(alloc *si.Allocation) *Allocation { _ = "STUB: not implemented"; return nil }

// this is a safety check placeholder and task group name must be set as a combo
// order is important as task group can be set without placeholder but not the other way around

// NewSIFromAllocation converts the Allocation into a SI object. This is a limited set of values that gets copied into
// the SI. This is only used to communicate *back* to the RM. All other fields are considered incoming fields from
// the RM into the core. The limited set of fields link the Allocation to an Application and Node.
func (a *Allocation) NewSIFromAllocation() *si.Allocation { _ = "STUB: not implemented"; return nil }

// needed in tests for restore

func (a *Allocation) String() string { _ = "STUB: not implemented"; return "" }

// GetAllocationKey returns the allocation key for this allocation.
func (a *Allocation) GetAllocationKey() string { _ = "STUB: not implemented"; return "" }

// GetApplicationID returns the application ID for this allocation.
func (a *Allocation) GetApplicationID() string { _ = "STUB: not implemented"; return "" }

// GetTaskGroup returns the task group name for this allocation.
func (a *Allocation) GetTaskGroup() string { _ = "STUB: not implemented"; return "" }

// GetCreateTime returns the time this allocation was created.
func (a *Allocation) GetCreateTime() time.Time {
	_ = "STUB: not implemented"
	return *

	// GetBindTime returns the time this allocation was bound.
	new(time.Time)
}

func (a *Allocation) GetBindTime() time.Time { _ = "STUB: not implemented"; return *new(time.Time) }

// SetBindTime sets the time this allocation was bound.
func (a *Allocation) SetBindTime(bindTime time.Time) { _ = "STUB: not implemented"; return }

// IsPlaceholderUsed returns whether this allocation is replacing a placeholder.
func (a *Allocation) IsPlaceholderUsed() bool { _ = "STUB: not implemented"; return false }

// SetPlaceholderUsed sets whether this allocation is replacing a placeholder.
func (a *Allocation) SetPlaceholderUsed(placeholderUsed bool) { _ = "STUB: not implemented"; return }

// GetPlaceholderCreateTime returns the placeholder's create time for this allocation, if applicable.
func (a *Allocation) GetPlaceholderCreateTime() time.Time {
	_ = "STUB: not implemented"
	return *new(time.Time)
}

// SetPlaceholderCreateTime updates the placeholder's creation time.
func (a *Allocation) SetPlaceholderCreateTime(placeholderCreateTime time.Time) {
	_ = "STUB: not implemented"
	return
}

// IsPlaceholder returns whether this allocation represents a placeholder.
func (a *Allocation) IsPlaceholder() bool { _ = "STUB: not implemented"; return false }

// IsOriginator returns whether this alloocation is the originator for the application.
func (a *Allocation) IsOriginator() bool { _ = "STUB: not implemented"; return false }

// GetNodeID gets the node this allocation is assigned to.
func (a *Allocation) GetNodeID() string { _ = "STUB: not implemented"; return "" }

// SetNodeID sets the node this allocation is assigned to.
func (a *Allocation) SetNodeID(nodeID string) { _ = "STUB: not implemented"; return }

// SetInstanceType sets node instance type for this allocation.
func (a *Allocation) SetInstanceType(instType string) { _ = "STUB: not implemented"; return }

// GetInstanceType return the type of the instance used by this allocation.
func (a *Allocation) GetInstanceType() string { _ = "STUB: not implemented"; return "" }

// GetPriority returns the priority of this allocation.
func (a *Allocation) GetPriority() int32 {
	_ = "STUB: not implemented"

	// IsReleased returns the release status of the allocation.
	return 0
}

func (a *Allocation) IsReleased() bool { _ = "STUB: not implemented"; return false }

// SetReleased updates the release status of the allocation.
func (a *Allocation) SetReleased(released bool) error { _ = "STUB: not implemented"; return nil }

// GetTagsClone returns the copy of the tags for this allocation.
func (a *Allocation) GetTagsClone() map[string]string { _ = "STUB: not implemented"; return nil }

// GetRelease returns the associated release for this allocation.
func (a *Allocation) GetRelease() *Allocation { _ = "STUB: not implemented"; return nil }

// SetRelease sets the release for this allocation.
func (a *Allocation) SetRelease(release *Allocation) { _ = "STUB: not implemented"; return }

// ClearRelease removes any release from this allocation.
func (a *Allocation) ClearRelease() { _ = "STUB: not implemented"; return }

// HasRelease determines if this allocation has an associated release.
func (a *Allocation) HasRelease() bool { _ = "STUB: not implemented"; return false }

// GetAllocatedResource returns a reference to the allocated resources for this allocation. This must be treated as read-only.
func (a *Allocation) GetAllocatedResource() *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

// SetAllocatedResource updates the allocated resources for this allocation.
func (a *Allocation) SetAllocatedResource(allocatedResource *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

// MarkPreempted marks the allocation as preempted.
func (a *Allocation) MarkPreempted() error { _ = "STUB: not implemented"; return nil }

// MarkUnPreempted unmarks the allocation as preempted.
func (a *Allocation) MarkUnPreempted() { _ = "STUB: not implemented"; return }

// IsPreempted returns whether the allocation has been marked for preemption or not.
func (a *Allocation) IsPreempted() bool { _ = "STUB: not implemented"; return false }

// CloneAllocationTags clones a tag map for safe copying.
func CloneAllocationTags(tags map[string]string) map[string]string {
	_ = "STUB: not implemented"
	return nil
}

// allocate marks this request as allocated and returns true if successful. A request may not be allocated multiple times.
func (a *Allocation) allocate() bool { _ = "STUB: not implemented"; return false }

// deallocate marks this request as pending and returns true if successful. A request may not be deallocated multiple times.
func (a *Allocation) deallocate() bool { _ = "STUB: not implemented"; return false }

// IsAllocated determines if this request has been allocated yet.
func (a *Allocation) IsAllocated() bool { _ = "STUB: not implemented"; return false }

// GetPreemptCheckTime returns the time this allocation was last evaluated for preemption.
func (a *Allocation) GetPreemptCheckTime() time.Time {
	_ = "STUB: not implemented"
	return *new(time.Time)
}

// UpdatePreemptCheckTime is used to mark when this allocation is evaluated for preemption.
func (a *Allocation) UpdatePreemptCheckTime() { _ = "STUB: not implemented"; return }

// GetRequiredNode gets the node (if any) required by this allocation.
func (a *Allocation) GetRequiredNode() string { _ = "STUB: not implemented"; return "" }

// SetRequiredNode sets the required node (used only by testing so lock is not taken)
func (a *Allocation) SetRequiredNode(node string) { _ = "STUB: not implemented"; return }

// IsAllowPreemptSelf returns whether preemption is allowed for this allocation.
func (a *Allocation) IsAllowPreemptSelf() bool { _ = "STUB: not implemented"; return false }

// IsAllowPreemptOther returns whether this allocation is allowed to preempt others.
func (a *Allocation) IsAllowPreemptOther() bool { _ = "STUB: not implemented"; return false }

// GetTag returns the value of a named tag or an empty string if not present.
func (a *Allocation) GetTag(tagName string) string { _ = "STUB: not implemented"; return "" }

// LogAllocationFailure keeps track of preconditions not being met for an allocation.
func (a *Allocation) LogAllocationFailure(message string, allocate bool) {
	_ = "STUB: not implemented"
	// for now, don't log reservations
	return
}

// SendPredicatesFailedEvent updates the event system with the reason for predicate failures.
// The map predicateErrors contains how many times certain predicates failed in the scheduling cycle for this ask.
func (a *Allocation) SendPredicatesFailedEvent(predicateErrors map[string]int) {
	_ = "STUB: not implemented"
	return
}

// SendRequiredNodePreemptionFailedEvent updates the event system with required node preemption failed event.
func (a *Allocation) SendRequiredNodePreemptionFailedEvent(node string) {
	_ = "STUB: not implemented"
	return
}

// SendPreemptedBySchedulerEvent updates the event system with the preemption event.
func (a *Allocation) SendPreemptedBySchedulerEvent(preemptorAllocKey, preemptorAppId, preemptorQueuePath string) {
	_ = "STUB: not implemented"
	return
}

// SendPreemptedByQuotaChangeEvent updates the event system with the Quota change preemption event.
func (a *Allocation) SendPreemptedByQuotaChangeEvent(queuePath string) {
	_ = "STUB: not implemented"
	return
}

// GetAllocationLog returns a list of log entries corresponding to allocation preconditions not being met.
func (a *Allocation) GetAllocationLog() []*AllocationLogEntry {
	_ = "STUB: not implemented"
	return nil
}

// MarkTriggeredPreemption marks the current allocation because it triggered preemption during scheduling.
func (a *Allocation) MarkTriggeredPreemption() { _ = "STUB: not implemented"; return }

// HasTriggeredPreemption returns whether this allocation has triggered preemption.
func (a *Allocation) HasTriggeredPreemption() bool { _ = "STUB: not implemented"; return false }

// LessThan compares two allocations by priority and then creation time.
func (a *Allocation) LessThan(other *Allocation) bool { _ = "STUB: not implemented"; return false }

// SetSchedulingAttempted marks whether scheduling has been attempted at least once for this allocation.
func (a *Allocation) SetSchedulingAttempted(attempted bool) { _ = "STUB: not implemented"; return }

// IsSchedulingAttempted determines whether scheduling has been attempted at least once for this allocation.
func (a *Allocation) IsSchedulingAttempted() bool { _ = "STUB: not implemented"; return false }

// SetScaleUpTriggered marks this allocation as having triggered the autoscaler.
func (a *Allocation) SetScaleUpTriggered(triggered bool) { _ = "STUB: not implemented"; return }

// HasTriggeredScaleUp determines if this allocation has triggered auto-scaling.
func (a *Allocation) HasTriggeredScaleUp() bool { _ = "STUB: not implemented"; return false }

func (a *Allocation) setHeadroomCheckFailed(headroom *resources.Resource, queue string) {
	_ = "STUB: not implemented"
	return
}

func (a *Allocation) setHeadroomCheckPassed(queue string) { _ = "STUB: not implemented"; return }

func (a *Allocation) setUserQuotaCheckFailed(available *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

func (a *Allocation) setUserQuotaCheckPassed() { _ = "STUB: not implemented"; return }

func (a *Allocation) IsForeign() bool { _ = "STUB: not implemented"; return false }

func (a *Allocation) IsPreemptable() bool { _ = "STUB: not implemented"; return false }

func (a *Allocation) GetAllocationName() string { _ = "STUB: not implemented"; return "" }
