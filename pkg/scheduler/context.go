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

	"github.com/apache/yunikorn-core/pkg/common/configs"
	"github.com/apache/yunikorn-core/pkg/handler"
	"github.com/apache/yunikorn-core/pkg/locking"
	"github.com/apache/yunikorn-core/pkg/rmproxy/rmevent"
	"github.com/apache/yunikorn-core/pkg/scheduler/objects"
	"github.com/apache/yunikorn-core/pkg/webservice/dao"
	"github.com/apache/yunikorn-scheduler-interface/lib/go/si"
)

const disableReservation = "DISABLE_RESERVATION"

type ClusterContext struct {
	partitions     map[string]*PartitionContext
	policyGroup    string
	rmEventHandler handler.EventHandler
	uuid           string

	// config values that change scheduling behaviour
	needPreemption      bool
	reservationDisabled bool

	rmInfo    map[string]*RMInformation
	startTime time.Time

	locking.RWMutex

	lastHealthCheckResult *dao.SchedulerHealthDAOInfo
}

type RMInformation struct {
	RMBuildInformation map[string]string
}

// Create a new cluster context to be used outside of the event system.
// test only
func NewClusterContext(rmID, policyGroup string, config []byte) (*ClusterContext, error) {
	_ = "STUB: not implemented"
	// load the config this returns a validated configuration
	return nil, nil
}

// create the context and set the policyGroup

// If reservation is turned off set the reservation delay to the maximum duration defined.
// The time package does not export maxDuration so use the equivalent from the math package.

// update the global config

func newClusterContext() *ClusterContext { _ = "STUB: not implemented"; return nil }

// If reservation is turned off set the reservation delay to the maximum duration defined.
// The time package does not export maxDuration so use the equivalent from the math package.

func (cc *ClusterContext) setEventHandler(rmHandler handler.EventHandler) {
	_ = "STUB: not implemented"
	return
}

// schedule is the main scheduling routine.
// Process each partition in the scheduler, walk over each queue and app to check if anything can be scheduled.
// This can be forked into a go routine per partition if needed to increase parallel allocations.
// Returns true if an allocation was able to be scheduled.
func (cc *ClusterContext) schedule() bool {
	_ = "STUB: not implemented"
	// schedule each partition defined in the cluster
	return false
}

// if there are no resources in the partition just skip

// a stopped partition does not allocate

// try reservations first

// placeholder replacement second

// nothing reserved that can be allocated try normal allocate

// communicate the removal to the RM

func (cc *ClusterContext) processRMRegistrationEvent(event *rmevent.RMRegistrationEvent) {
	_ = "STUB: not implemented"
	return
}

// we should not have any partitions set at this point

// load the config this returns a validated configuration

// update global scheduler configs, set the policyGroup for this cluster

// store the build information of RM

// Done, notify channel

func (cc *ClusterContext) processRMConfigUpdateEvent(event *rmevent.RMConfigUpdateEvent) {
	_ = "STUB: not implemented"
	return
}

// need to enhance the check to support multiple RMs

// set extra configuration

// load the config this returns a validated configuration

// skip update if config has not changed

// update scheduler configuration

// Done, notify channel

// update global scheduler configs

func (cc *ClusterContext) handleRMUpdateNodeEvent(event *rmevent.RMUpdateNodeEvent) {
	_ = "STUB: not implemented"
	return
}

// processNodes process all node requests: add, remove and update.
func (cc *ClusterContext) processNodes(request *si.NodeRequest) { _ = "STUB: not implemented"; return }

// nil nodes must be skipped

// inform the RM which nodes have been accepted/rejected

// Called when a RM re-registers. This triggers a full clean up.
// Registration expects everything to be clean.
func (cc *ClusterContext) removePartitionsByRMID(event *rmevent.RMPartitionsRemoveEvent) {
	_ = "STUB: not implemented"
	return
}

// Just remove corresponding partitions

// Done, notify channel

// Locked version of the configuration update called outside of event system.
// Updates the current config via the config loader.
// Used in test only, normal updates use the internal call
func (cc *ClusterContext) UpdateRMSchedulerConfig(rmID string, config []byte) error {
	_ = "STUB: not implemented"
	return nil
}

// load the config this returns a validated configuration

// update global scheduler configs

// Update or set the scheduler config. If the partitions list does not contain the specific partition it creates a new
// partition otherwise it performs an update.
// Called if the config file is updated, indirectly when the webservice is called.
// During tests this is called outside of the even system to init.
// unlocked call must only be called holding the ClusterContext lock
func (cc *ClusterContext) updateSchedulerConfig(conf *configs.SchedulerConfig, rmID string) error {
	_ = "STUB: not implemented"
	return nil
}

// walk over the partitions in the config: update existing ones

// make sure the new info passes all checks

// checks passed perform the real update

// not found: new partition, no checks needed

// add it to the partitions to update

// get the removed partitions, mark them as deleted

// Get the config name.
func (cc *ClusterContext) GetPolicyGroup() string { _ = "STUB: not implemented"; return "" }

func (cc *ClusterContext) GetStartTime() time.Time {
	_ = "STUB: not implemented"
	return *new(time.Time)
}

func (cc *ClusterContext) GetRMInfoMapClone() map[string]*RMInformation {
	_ = "STUB: not implemented"
	return nil
}

func (cc *ClusterContext) GetPartitionMapClone() map[string]*PartitionContext {
	_ = "STUB: not implemented"
	return nil
}

func (cc *ClusterContext) GetPartition(partitionName string) *PartitionContext {
	_ = "STUB: not implemented"
	return nil
}

func (cc *ClusterContext) GetPartitionWithoutClusterID(partitionName string) *PartitionContext {
	_ = "STUB: not implemented"
	return nil
}

// Get the scheduling application based on the ID from the partition.
// Returns nil if the partition or app cannot be found.
// Visible for tests
func (cc *ClusterContext) GetApplication(appID, partitionName string) *objects.Application {
	_ = "STUB: not implemented"
	return nil
}

// Get the scheduling queue based on the queue path name from the partition.
// Returns nil if the partition or queue cannot be found.
// Visible for tests
func (cc *ClusterContext) GetQueue(queueName string, partitionName string) *objects.Queue {
	_ = "STUB: not implemented"
	return nil
}

// Process the application update. Add and remove applications from the partitions.
// Lock free call, all updates occur on the underlying partition which is locked, or via events.
func (cc *ClusterContext) handleRMUpdateApplicationEvent(event *rmevent.RMUpdateApplicationEvent) {
	_ = "STUB: not implemented"
	return
}

// convert and resolve the user: cache can be set per partition
// need to do this before we create the application

// create a new app object and add it to the partition (partition logs details)

// Respond to RMProxy with accepted and rejected apps if needed

// Update metrics with removed applications

func (cc *ClusterContext) NeedPreemption() bool { _ = "STUB: not implemented"; return false }

// Callback from the partition manager to finalise the removal of the partition
func (cc *ClusterContext) removePartition(partitionName string) { _ = "STUB: not implemented"; return }

// addNode adds a new node to the cluster enforcing just one unlimited node in the cluster.
// nil nodeInfo objects must be filtered out before calling this function
func (cc *ClusterContext) addNode(nodeInfo *si.NodeInfo, schedulable bool) error {
	_ = "STUB: not implemented"
	return nil
}

//nolint:godox //TODO: assess impact of partition metrics (this never hit the partition)

// updateNode updates an existing node of the cluster.
// nil nodeInfo objects must be filtered out before calling this function
func (cc *ClusterContext) updateNode(nodeInfo *si.NodeInfo) { _ = "STUB: not implemented"; return }

// set the state to not schedulable

// set the state to schedulable

// set the state to not schedulable then tell the partition to clean up

// notify the shim allocations have been released from node

// Process an ask and allocation update request.
// - Add new allocations for the application(s).
// - Add new asks and remove released asks for the application(s).
// - Release allocations for the application(s).
// Lock free call, all updates occur on the underlying application which is locked or via events.
func (cc *ClusterContext) handleRMUpdateAllocationEvent(event *rmevent.RMUpdateAllocationEvent) {
	_ = "STUB: not implemented"
	return
}

func (cc *ClusterContext) processAllocations(request *si.AllocationRequest) {
	_ = "STUB: not implemented"
	// Send rejected allocations back to RM
	return
}

// Send to scheduler

// try to get partition

// at some point, we may need to handle new requests as well

// Reject allocs returned to RM proxy for the apps and partitions not found

func (cc *ClusterContext) processAllocationReleases(releases []*si.AllocationRelease, rmID string) {
	_ = "STUB: not implemented"
	return
}

// notify the RM of the exact released allocations

// notify the RM of the confirmed allocations (placeholder swap & preemption)

// Create a RM update event to notify RM of new allocations
// Lock free call, all updates occur via events.
func (cc *ClusterContext) notifyRMNewAllocation(rmID string, alloc *objects.Allocation) {
	_ = "STUB: not implemented"
	return
}

// communicate the allocation to the RM synchronously

// Wait from channel

// Create a RM update event to notify RM of released allocations
// Lock free call, all updates occur via events.
func (cc *ClusterContext) notifyRMAllocationReleased(rmID string, partitionName string, released []*objects.Allocation, terminationType si.TerminationType, message string) {
	_ = "STUB: not implemented"
	return
}

// Wait from channel

// Get a scheduling node based on its name from the partition.
// Returns nil if the partition or node cannot be found.
// Visible for tests
func (cc *ClusterContext) GetNode(nodeID, partitionName string) *objects.Node {
	_ = "STUB: not implemented"
	return nil
}

func (cc *ClusterContext) SetRMInfo(rmID string, rmBuildInformation map[string]string) {
	_ = "STUB: not implemented"
	return
}

func (cc *ClusterContext) GetLastHealthCheckResult() *dao.SchedulerHealthDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

func (cc *ClusterContext) SetLastHealthCheckResult(c *dao.SchedulerHealthDAOInfo) {
	_ = "STUB: not implemented"
	return
}

func (cc *ClusterContext) GetUUID() string { _ = "STUB: not implemented"; return "" }

func (cc *ClusterContext) Stop() { _ = "STUB: not implemented"; return }
