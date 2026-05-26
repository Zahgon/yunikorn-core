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
	"github.com/apache/yunikorn-core/pkg/common/resources"
	"github.com/apache/yunikorn-core/pkg/handler"
)

// Main Scheduler service that starts the needed sub services
type Scheduler struct {
	clusterContext  *ClusterContext  // main context
	pendingEvents   chan interface{} // queue for events
	activityPending chan bool        // activity pending channel
	stop            chan struct{}    // channel to signal stop request
	healthChecker   *HealthChecker
	nodesMonitor    *nodesResourceUsageMonitor
}

func NewScheduler() *Scheduler { _ = "STUB: not implemented"; return nil }

// Start service
func (s *Scheduler) StartService(handlers handler.EventHandlers, manualSchedule bool) {
	_ = "STUB: not implemented"
	// set the proxy handler in the context
	return
}

// Start event handlers

// Start resource monitor if necessary (majorly for testing)

// Start health check periodically

// Internal start scheduling service
func (s *Scheduler) internalSchedule() { _ = "STUB: not implemented"; return }

// activity pending

// timeout, run scheduler anyway

func (s *Scheduler) internalInspectOutstandingRequests() { _ = "STUB: not implemented"; return }

func (s *Scheduler) internalQuotaPreemption() { _ = "STUB: not implemented"; return }

// Implement methods for Scheduler events
func (s *Scheduler) HandleEvent(ev interface{}) { _ = "STUB: not implemented"; return }

func enqueueAndCheckFull(queue chan interface{}, ev interface{}) { _ = "STUB: not implemented"; return }

func (s *Scheduler) handleRMEvent() { _ = "STUB: not implemented"; return }

// registerActivity is used to notify the scheduler that some activity that may impact scheduling results has occurred.
func (s *Scheduler) registerActivity() { _ = "STUB: not implemented"; return }

// activity registered

// buffer is full, activity will be processed at the next available opportunity

func (s *Scheduler) triggerQuotaPreemption() { _ = "STUB: not implemented"; return }

// inspect on the outstanding requests for each of the queues,
// update request state accordingly to shim if needed.
// this function filters out all outstanding requests that being
// skipped due to insufficient cluster resources and update the
// state through the ContainerSchedulingStateUpdaterPlugin in order
// to trigger the auto-scaling.
func (s *Scheduler) inspectOutstandingRequests() (int, *resources.Resource) {
	_ = "STUB: not implemented"
	return 0, nil
}

// schedule each partition defined in the cluster

// these asks are queue outstanding requests,
// they can fit into the max head room, but they are pending because lack of partition resources

// Visible by tests
func (s *Scheduler) GetClusterContext() *ClusterContext { _ = "STUB: not implemented"; return nil }

// The scheduler for testing which runs nAlloc times the normal schedule routine.
// Visible by tests
func (s *Scheduler) MultiStepSchedule(nAlloc int) { _ = "STUB: not implemented"; return }

// sometimes the smoke tests are failing because they are competing CPU resources.
// each scheduling cycle, let's sleep for a small amount of time (100ms),
// this can ensure even CPU is intensive, the main thread can give up some CPU time
// for other go routines to process, such as event handling routines.
// Note, this sleep only works in tests.

func (s *Scheduler) Stop() { _ = "STUB: not implemented"; return }
