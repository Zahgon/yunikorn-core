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
	"github.com/apache/yunikorn-core/pkg/locking"
	"github.com/apache/yunikorn-core/pkg/webservice/dao"
)

type UserTracker struct {
	userName string // Name of the user for which usage is being tracked upon

	// Holds group tracker object for every application user runs.
	// Group is not fixed for user unlike other systems and would be selected based on queue limit config processing flow and may vary for different applications.
	// Hence, group tracker object may vary for same user running different applications linked through this map with key as application id
	// and group tracker object as value.
	appGroupTrackers map[string]*GroupTracker
	queueTracker     *QueueTracker // Holds the actual resource usage of queue path where application runs
	events           *ugmEvents

	locking.RWMutex
}

func newUserTracker(userName string, ugmEvents *ugmEvents) *UserTracker {
	_ = "STUB: not implemented"
	return nil
}

func (ut *UserTracker) increaseTrackedResource(queuePath string, applicationID string, usage *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

func (ut *UserTracker) decreaseTrackedResource(queuePath string, applicationID string, usage *resources.Resource, removeApp bool) bool {
	_ = "STUB: not implemented"
	return false
}

func (ut *UserTracker) hasGroupForApp(applicationID string) bool {
	_ = "STUB: not implemented"
	return false
}

func (ut *UserTracker) setGroupForApp(applicationID string, groupTrack *GroupTracker) {
	_ = "STUB: not implemented"
	return
}

func (ut *UserTracker) getGroupForApp(applicationID string) string {
	_ = "STUB: not implemented"
	return ""
}

func (ut *UserTracker) getTrackedApplications() map[string]*GroupTracker {
	_ = "STUB: not implemented"
	return nil
}

func (ut *UserTracker) setLimits(queuePath string, resource *resources.Resource, maxApps uint64, useWildCard bool, doWildCardCheck bool) {
	_ = "STUB: not implemented"
	return
}

func (ut *UserTracker) clearLimits(queuePath string, doWildCardCheck bool) {
	_ = "STUB: not implemented"
	return
}

// headroom calculate the resource headroom for the user in the hierarchy defined
// Note: headroom of queue tracker is not read-only.
// It traverses the queue hierarchy and creates a childQueueTracker if it does not exist.
func (ut *UserTracker) headroom(hierarchy []string) *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

// GetResourceUsageDAOInfo returns the DAO object used in the REST API for this user tracker
func (ut *UserTracker) GetResourceUsageDAOInfo() *dao.UserResourceUsageDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

func (ut *UserTracker) isQueuePathTrackedCompletely(hierarchy []string) bool {
	_ = "STUB: not implemented"
	return false
}

func (ut *UserTracker) isUnlinkRequired(hierarchy []string) bool {
	_ = "STUB: not implemented"
	return false
}

func (ut *UserTracker) unlinkQT(hierarchy []string) bool { _ = "STUB: not implemented"; return false }

func (ut *UserTracker) canBeRemoved() bool { _ = "STUB: not implemented"; return false }

// canRunApp checks if the user is allowed to run the application in the queue defined in hierarchy.
// Note: canRunApp of queue tracker is not read-only.
// It traverses the queue hierarchy and creates a childQueueTracker if it does not exist.
func (ut *UserTracker) canRunApp(hierarchy []string, applicationID string) bool {
	_ = "STUB: not implemented"
	return false
}

// GetMaxResources returns a map of the maxResources for all queues registered under this user tracker.
// The key into the map is the queue path.
// This should only be used in test
func (ut *UserTracker) GetMaxResources() map[string]*resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

// GetMaxApplications returns a map of the maxRunningApps for all queues registered under this user tracker.
// The key into the map is the queue path.
// This should only be used in test
func (ut *UserTracker) GetMaxApplications() map[string]uint64 {
	_ = "STUB: not implemented"
	return nil
}

// getUsedResources returns a map of the usedResources for all queues registered under this user tracker.
// The key into the map is the queue path.
// This should only be used in test
func (ut *UserTracker) getUsedResources() map[string]*resources.Resource {
	_ = "STUB: not implemented"
	return nil
}
