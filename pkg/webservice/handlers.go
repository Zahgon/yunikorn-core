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

package webservice

import (
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"

	"go.uber.org/zap"

	"github.com/apache/yunikorn-core/pkg/common"
	"github.com/apache/yunikorn-core/pkg/common/configs"
	"github.com/apache/yunikorn-core/pkg/log"
	"github.com/apache/yunikorn-core/pkg/metrics/history"
	"github.com/apache/yunikorn-core/pkg/scheduler"
	"github.com/apache/yunikorn-core/pkg/scheduler/objects"
	"github.com/apache/yunikorn-core/pkg/webservice/dao"
)

const (
	PartitionDoesNotExists   = "Partition not found"
	MissingParamsName        = "Missing parameters"
	QueueDoesNotExists       = "Queue not found"
	InvalidUserName          = "Invalid user name"
	InvalidGroupName         = "Invalid group name"
	UserDoesNotExists        = "User not found"
	GroupDoesNotExists       = "Group not found"
	ApplicationDoesNotExists = "Application not found"
	NodeDoesNotExists        = "Node not found"

	AppStateActive    = "active"
	AppStateRejected  = "rejected"
	AppStateCompleted = "completed"

	WSBase    = "/ws/v1"
	DebugBase = "/debug"
)

var allowedActiveStatusMsg string
var allowedAppActiveStatuses map[string]bool
var streamingLimiter *StreamingLimiter
var maxRESTResponseSize atomic.Uint64

func init() {
	allowedAppActiveStatuses = make(map[string]bool)

	allowedAppActiveStatuses[strings.ToLower(objects.New.String())] = true
	allowedAppActiveStatuses[strings.ToLower(objects.Accepted.String())] = true
	allowedAppActiveStatuses[strings.ToLower(objects.Running.String())] = true
	allowedAppActiveStatuses[strings.ToLower(objects.Completing.String())] = true
	allowedAppActiveStatuses[strings.ToLower(objects.Failing.String())] = true
	allowedAppActiveStatuses[strings.ToLower(objects.Resuming.String())] = true

	var activeStatuses []string
	for k := range allowedAppActiveStatuses {
		activeStatuses = append(activeStatuses, k)
	}
	allowedActiveStatusMsg = fmt.Sprintf("Only following active statuses are allowed: %s", strings.Join(activeStatuses, ","))

	streamingLimiter = NewStreamingLimiter()

	configs.AddConfigMapCallback("rest-response-size", func() {
		newSize := common.GetConfigurationUint(configs.GetConfigMap(), configs.CMRESTResponseSize, configs.DefaultRESTResponseSize)
		if newSize == 0 {
			log.Log(log.REST).Warn("Illegal value `0` for config key, using default",
				zap.String("key", configs.CMRESTResponseSize),
				zap.Uint64("default", configs.DefaultRESTResponseSize))
			newSize = configs.DefaultRESTResponseSize
		}

		log.Log(log.REST).Info("Reloading max REST event response size setting",
			zap.Uint64("current", maxRESTResponseSize.Load()),
			zap.Uint64("new", newSize))
		maxRESTResponseSize.Store(newSize)
	})
	maxRESTResponseSize.Store(configs.DefaultRESTResponseSize)
}

// redirectDebug redirect calls that used to be part of "/ws/v1" to "/debug"
// Moving the URl permanently for requests that should not have been part of the standard list
func redirectDebug(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

// replace the path: we know we have the right URL as the router would not have called this

// do as recommended in the RFC 7321, 6.4.2

//nolint:gosec // safe to ignore, body contains server side output and is not based on user input

func getStackInfo(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

func getClusterInfo(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

func validateQueue(queuePath string) error { _ = "STUB: not implemented"; return nil }

func validateConf(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

func writeHeaders(w http.ResponseWriter, method string) { _ = "STUB: not implemented"; return }

func buildJSONErrorResponse(w http.ResponseWriter, detail string, code int) {
	_ = "STUB: not implemented"
	return
}

func getClusterJSON(partition *scheduler.PartitionContext) *dao.ClusterDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

func getClusterUtilJSON(partition *scheduler.PartitionContext) []*dao.ClusterUtilDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

func getAllocationDAO(alloc *objects.Allocation) *dao.AllocationDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

func getForeignAllocationDAO(alloc *objects.Allocation) *dao.ForeignAllocationDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

func getAllocationsDAO(allocations []*objects.Allocation) []*dao.AllocationDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

func getForeignAllocationsDAO(allocations []*objects.Allocation) []*dao.ForeignAllocationDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

func getPlaceholderDAO(ph *objects.PlaceholderData) *dao.PlaceholderDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

func getPlaceholdersDAO(entries []*objects.PlaceholderData) []*dao.PlaceholderDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

func getStateDAO(entry *objects.StateLogEntry) *dao.StateDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

func getStatesDAO(entries []*objects.StateLogEntry) []*dao.StateDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

func getApplicationDAO(app *objects.Application) *dao.ApplicationDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

// The resource history is only correct in COMPLETING or COMPLETED app state.

func getAllocationLogsDAO(logEntries []*objects.AllocationLogEntry) []*dao.AllocationAskLogDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

func getAllocationAskDAO(ask *objects.Allocation) *dao.AllocationAskDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

func getAllocationAsksDAO(asks []*objects.Allocation) []*dao.AllocationAskDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

func getNodeDAO(node *objects.Node) *dao.NodeDAOInfo { _ = "STUB: not implemented"; return nil }

func getNodesDAO(entries []*objects.Node) []*dao.NodeDAOInfo { _ = "STUB: not implemented"; return nil }

// getNodeUtilisation loads the node utilisation based on the dominant resource used
// for the default partition. Dominant resource is defined as the highest utilised resource
// type on the root queue based on the registered resources.
// Only check the default partition
// Deprecated - To be removed in next major release. Replaced with getNodesUtilisations
func getNodeUtilisation(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

// calculate the dominant resource based on root queue usage and size

// if no nodes have been registered return an empty object

// if nothing is used we get an empty dominant resource and return an empty object

// getNodesUtilJSON loads the nodes utilisation for a partition for a specific resource type.
// Deprecated - To be removed in next major release. Replaced with getPartitionNodesUtilJSON
func getNodesUtilJSON(partition *scheduler.PartitionContext, name string) *dao.NodesUtilDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

// check resource exist or not: only count if node advertises the resource

// if resource exist in node, record the bucket it should go into,
// otherwise none is used, and it should end up in the 0 bucket

// put number of nodes and node name to different buckets

func getNodeUtilisations(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

// getPartitionNodesUtilJSON retrieves the utilization of all resource types for nodes within a specific partition.
func getPartitionNodesUtilJSON(partition *scheduler.PartitionContext) *dao.PartitionNodesUtilDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

// 10 buckets, each bucket contains number of nodes
// 10 buckets, each bucket contains node name list

// key is resource type, value is UtilizationBucket

// put nodes to buckets

// append to bucket based on resource type, only count if node advertises the resource

// create resource bucket if not exist

// build result

func getApplicationHistory(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

// There is nothing to return but we did not really encounter a problem

// get a copy of the records: if the array contains nil values they will always be at the
// start and we cannot shortcut the loop using a break, we must finish iterating

func getContainerHistory(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

// There is nothing to return but we did not really encounter a problem

// get a copy of the records: if the array contains nil values they will always be at the
// start and we cannot shortcut the loop using a break, we must finish iterating

func getClusterConfig(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

// check if we have a request for json output

func getClusterConfigDAO() *dao.ConfigDAOInfo {
	_ = "STUB: not implemented"
	// merge core config with extra config
	return nil
}

func checkHealthStatus(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

// Fetch last healthCheck result

func getPartitions(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

func getPartitionQueues(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

func getPartitionQueue(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

func getPartitionNodes(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

func getPartitionNode(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

func getQueueApplications(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func getPartitionApplicationsByState(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func getApplication(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

func getPartitionRules(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

func getQueueApplicationsByState(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func getPartitionInfoDAO(lists map[string]*scheduler.PartitionContext) []*dao.PartitionInfo {
	_ = "STUB: not implemented"
	return nil
}

func getAppHistoryDAO(records []*history.MetricsRecord) []*dao.ApplicationHistoryDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

func getPartitionNodesDAO(lists map[string]*scheduler.PartitionContext) []*dao.NodesDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

func getContainerHistoryDAO(records []*history.MetricsRecord) []*dao.ContainerHistoryDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

func getApplicationsDAO(lists map[string]*scheduler.PartitionContext) []*dao.ApplicationDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

func getPlacementRulesDAO(lists map[string]*scheduler.PartitionContext) []*dao.RuleDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

func getPartitionQueuesDAO(lists map[string]*scheduler.PartitionContext) []dao.PartitionQueueDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

func getClusterDAO(lists map[string]*scheduler.PartitionContext) []*dao.ClusterDAOInfo {
	_ = "STUB: not implemented"
	return nil
}

func getRMBuildInformation(lists map[string]*scheduler.RMInformation) []map[string]string {
	_ = "STUB: not implemented"
	return nil
}

func getResourceManagerDiagnostics() map[string]interface{} { _ = "STUB: not implemented"; return nil }

// if the RM has not registered state dump the plugin will be nil

// get state dump from RM

// might be not implemented

// convert to JSON map

func getMetrics(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

func getUsersResourceUsage(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func getUserResourceUsage(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func getGroupsResourceUsage(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func getGroupResourceUsage(w http.ResponseWriter, r *http.Request) {
	_ = "STUB: not implemented"
	return
}

func getEvents(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

func getStream(w http.ResponseWriter, r *http.Request) { _ = "STUB: not implemented"; return }

// make sure both deadlines can be set

// Reading events in an infinite loop until either the client disconnects or Yunikorn closes the channel.
// This results in a persistent HTTP connection where the message body is never closed.
// Write deadline is adjusted before sending data to the client.

// should not fail at this point

// status code is already 200 at this point

// the channel was closed by the event system itself

// status code is 200 at this point, cannot be changed

// status code is 200 at this point, cannot be changed
