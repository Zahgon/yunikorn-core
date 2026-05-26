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

package ugm

import (
	"github.com/apache/yunikorn-core/pkg/common/resources"
	"github.com/apache/yunikorn-core/pkg/webservice/dao"
)

// The QueueTracker is designed to be lock free and should remain as such.
// Each QueueTracker object is always only linked to single UserTracker or GroupTracker. The responsibility of managing locks is delegated to those objects.
type QueueTracker struct {
	queueName           string
	queuePath           string
	resourceUsage       *resources.Resource
	runningApplications map[string]bool
	maxResources        *resources.Resource
	maxRunningApps      uint64
	childQueueTrackers  map[string]*QueueTracker
	useWildCard         bool
}

func newRootQueueTracker(trackType trackingType) *QueueTracker {
	_ = "STUB: not implemented"
	return nil
}

func newQueueTracker(queuePath string, queueName string, trackType trackingType) *QueueTracker {
	_ = "STUB: not implemented"
	return nil
}

// Override user/group specific limits with wild card limit settings

type trackingType int

const (
	none trackingType = iota
	user
	group
)

func (tt trackingType) String() string { _ = "STUB: not implemented"; return "" }

// Note: Lock free call. The Lock of the linked tracker (UserTracker and GroupTracker) should be held before calling this function.
func (qt *QueueTracker) increaseTrackedResource(hierarchy []string, applicationID string, trackType trackingType, usage *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

// depth first: all the way to the leaf, create if not exists
// more than 1 in the slice means we need to recurse down

// needed as we might be both adding and removing

// Note: Lock free call. The Lock of the linked tracker (UserTracker and GroupTracker) should be held before calling this function.
func (qt *QueueTracker) decreaseTrackedResource(hierarchy []string, applicationID string, usage *resources.Resource, removeApp bool) bool {
	_ = "STUB: not implemented"
	return false
}

// depth first: all the way to the leaf, return false if not exists
// more than 1 in the slice means we need to recurse down

// Determine if the queue tracker should be removed

// Note: Lock free call. The Lock of the linked tracker (UserTracker and GroupTracker) should be held before calling this function.
func (qt *QueueTracker) setLimit(hierarchy []string, maxResource *resources.Resource, maxApps uint64, useWildCard bool, trackType trackingType, doWildCardCheck bool) {
	_ = "STUB: not implemented"
	return
}

// depth first: all the way to the leaf, create if not exists
// more than 1 in the slice means we need to recurse down

// don't override named user/group specific limits with wild card limits

// Note: Lock free call. The Lock of the linked tracker (UserTracker and GroupTracker) should be held before calling this function.
// Note: headroom is not read-only, it also traverses the queue hierarchy and creates childQueueTracker if it does not exist.
func (qt *QueueTracker) headroom(hierarchy []string, trackType trackingType) *resources.Resource {
	_ = "STUB: not implemented"
	// depth first: all the way to the leaf, create if not exists
	// more than 1 in the slice means we need to recurse down
	return nil
}

// arrived at the leaf or on the way out: check against current max if set

// getResourceUsageDAOInfo returns the REST representation of the queue tracker
// Note: Lock free call. The RLock of the linked tracker (UserTracker and GroupTracker) should be held before calling this function.
func (qt *QueueTracker) getResourceUsageDAOInfo() *dao.ResourceUsageDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

// getMaxResources returns a map of all maxResources defined in the queue hierarchy.
// Note: Lock free call. The RLock of the linked tracker (UserTracker and GroupTracker) should be held before calling this function.
func (qt *QueueTracker) getMaxResources() map[string]*resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

// getMaxApplications returns a map of all maxRunningApps defined in the queue hierarchy.
// Note: Lock free call. The RLock of the linked tracker (UserTracker and GroupTracker) should be held before calling this function.
func (qt *QueueTracker) getMaxApplications() map[string]uint64 {
	_ = "STUB: not implemented"
	return nil
}

// getUsedResources returns a map of all resourceUsage defined in the queue hierarchy.
// Note: Lock free call. The RLock of the linked tracker (UserTracker and GroupTracker) should be held before calling this function.
func (qt *QueueTracker) getUsedResources() map[string]*resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

// isQueuePathTrackedCompletely Traverse queue path upto the end queue through its linkage
// to confirm entire queuePath has been tracked completely or not
// Note: Lock free call. The RLock of the linked tracker (UserTracker and GroupTracker) should be held before calling this function.
func (qt *QueueTracker) isQueuePathTrackedCompletely(hierarchy []string) bool {
	_ = "STUB: not implemented"
	// depth first: all the way to the leaf, ignore if not exists
	// more than 1 in the slice means we need to recurse down
	return false
}

// reach end of hierarchy

// isUnlinkRequired Traverse queue path upto the leaf queue and decide whether
// linkage needs to be removed or not based on the running applications.
// If there are any running applications in end leaf queue, we should remove the linkage between
// the leaf and its parent queue using unlink method. Otherwise, we should leave as it is.
// Note: Lock free call. The RLock of the linked tracker (UserTracker and GroupTracker) should be held before calling this function.
func (qt *QueueTracker) isUnlinkRequired(hierarchy []string) bool {
	_ = "STUB: not implemented"
	// depth first: all the way to the leaf, ignore if not exists
	// more than 1 in the slice means we need to recurse down
	return false
}

// reach end of hierarchy

// unlink Traverse queue path upto the end queue. If end queue has any more child queue trackers,
// then goes upto each child queue and removes the linkage with its immediate parent
// Note: Lock free call. The Lock of the linked tracker (UserTracker and GroupTracker) should be held before calling this function.
func (qt *QueueTracker) unlink(hierarchy []string) bool { _ = "STUB: not implemented"; return false }

// depth first: all the way to the leaf, ignore if not exists
// more than 1 in the slice means we need to recurse down

// returning false, so that it comes out when end queue detach itself from its immediate parent.
// i.e., once leaf detached from root.parent for root.parent.leaf queue path.
// otherwise, detachment continues all the way upto the root, even parent from root. which is not needed.

// reach end of hierarchy, unlink all queues under this queue

// decreaseTrackedResourceUsageDownwards queuePath either could be parent or leaf queue path.
// If it is parent queue path, then reset resourceUsage and runningApplications for all child queues,
// If it is leaf queue path, reset resourceUsage and runningApplications for queue trackers in this queue path.
// Note: Lock free call. The Lock of the linked tracker (UserTracker and GroupTracker) should be held before calling this function.
func (qt *QueueTracker) decreaseTrackedResourceUsageDownwards(hierarchy []string) map[string]bool {
	_ = "STUB: not implemented"
	// depth first: all the way to the leaf, ignore if not exists
	// more than 1 in the slice means we need to recurse down
	return nil
}

// reach end of hierarchy, remove all resources under this queue

// runningApplications in parent queue should contain all the running applications in child queues,
// so we don't need to update removedApplications from child queue result.

// Note: Lock free call. The Lock of the linked tracker (UserTracker and GroupTracker) should be held before calling this function.
// Note: canRunApp is not read-only, it also traverses the queue hierarchy and creates a childQueueTracker if it does not exist.
func (qt *QueueTracker) canRunApp(hierarchy []string, applicationID string, trackType trackingType) bool {
	_ = "STUB: not implemented"
	// depth first: all the way to the leaf, create if not exists
	// more than 1 in the slice means we need to recurse down
	return false
}

// arrived at the leaf or on the way out: check against current max if set

// apply user/group specific limit settings set if configured, otherwise use wild card limit settings
//nolint: gosec

// canBeRemoved Start from root and reach all levels of queue hierarchy to confirm whether corresponding queue tracker
// object can be removed from ugm or not. Based on running applications, resource usage, child queue trackers, max running apps, max resources etc
// it decides the removal. It returns false the moment it sees any unexpected values for any queue in any levels.
// Note: Lock free call. The RLock of the linked tracker (UserTracker and GroupTracker) should be held before calling this function.
func (qt *QueueTracker) canBeRemoved() bool { _ = "STUB: not implemented"; return false }

// quick check to avoid further traversal

// reached leaf queues, no more to traverse

func (qt *QueueTracker) canBeRemovedInternal() bool { _ = "STUB: not implemented"; return false }
