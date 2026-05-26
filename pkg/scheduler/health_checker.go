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

	"github.com/apache/yunikorn-core/pkg/locking"
	"github.com/apache/yunikorn-core/pkg/metrics"
	"github.com/apache/yunikorn-core/pkg/scheduler/objects"
	"github.com/apache/yunikorn-core/pkg/webservice/dao"
)

type HealthChecker struct {
	context       *ClusterContext
	confWatcherId string

	// mutable values require locking
	stopChan *chan struct{}
	period   time.Duration
	enabled  bool

	locking.RWMutex
}

func NewHealthChecker(schedulerContext *ClusterContext) *HealthChecker {
	_ = "STUB: not implemented"
	return nil
}

func (c *HealthChecker) GetPeriod() time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

func (c *HealthChecker) IsEnabled() bool { _ = "STUB: not implemented"; return false }

func (c *HealthChecker) readPeriod() time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

// Start executes healthCheck service in the background
func (c *HealthChecker) Start() { _ = "STUB: not implemented"; return }

func (c *HealthChecker) startInternal(runImmediately bool) { _ = "STUB: not implemented"; return }

// disabled

func (c *HealthChecker) Stop() { _ = "STUB: not implemented"; return }

func (c *HealthChecker) Restart() { _ = "STUB: not implemented"; return }

func (c *HealthChecker) reloadConfig() { _ = "STUB: not implemented"; return }

func (c *HealthChecker) isRestartNeeded() bool { _ = "STUB: not implemented"; return false }

func (c *HealthChecker) runOnce() { _ = "STUB: not implemented"; return }

func updateSchedulerLastHealthStatus(latest *dao.SchedulerHealthDAOInfo, schedulerContext *ClusterContext) {
	_ = "STUB: not implemented"
	return
}

func GetSchedulerHealthStatus(metrics *metrics.SchedulerMetrics, schedulerContext *ClusterContext) dao.SchedulerHealthDAOInfo {
	_ = "STUB: not implemented"
	return *new(dao.SchedulerHealthDAOInfo)
}

func CreateCheckInfo(succeeded bool, name, description, message string) dao.HealthCheckInfo {
	_ = "STUB: not implemented"
	return *new(dao.HealthCheckInfo)
}

func checkSchedulingErrors(metrics *metrics.SchedulerMetrics) dao.HealthCheckInfo {
	_ = "STUB: not implemented"
	return *new(dao.HealthCheckInfo)
}

func checkFailedNodes(metrics *metrics.SchedulerMetrics) dao.HealthCheckInfo {
	_ = "STUB: not implemented"
	return *new(dao.HealthCheckInfo)
}

func checkSchedulingContext(schedulerContext *ClusterContext) []dao.HealthCheckInfo {
	_ = "STUB: not implemented"
	// check for negative resources
	return nil
}

// total partition resource = sum of node resources

// node total resource = allocated resource + occupied resource + available resource

// check reservation/node ration

// check for orphan allocations

// check if there are allocations assigned to an app but there are missing from the nodes

// mark it as succeeded for a while until we will know what is not considered a normal value anymore

func checkAppAllocations(app *objects.Application, nodes objects.NodeCollection) []*objects.Allocation {
	_ = "STUB: not implemented"
	return nil
}

func checkNodeAllocations(node *objects.Node, partitionContext *PartitionContext) []*objects.Allocation {
	_ = "STUB: not implemented"
	return nil
}
