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

package rmproxy

import (
	"github.com/apache/yunikorn-core/pkg/handler"
	"github.com/apache/yunikorn-core/pkg/locking"
	"github.com/apache/yunikorn-core/pkg/rmproxy/rmevent"
	"github.com/apache/yunikorn-scheduler-interface/lib/go/api"
	"github.com/apache/yunikorn-scheduler-interface/lib/go/si"
)

// Gateway to talk to ResourceManager (behind grpc/API of scheduler-interface)
type RMProxy struct {
	schedulerEventHandler handler.EventHandler // read-only, no lock needed to access it
	stop                  chan struct{}

	// Internal fields
	pendingRMEvents chan interface{}

	rmIDToCallback map[string]api.ResourceManagerCallback

	locking.RWMutex
}

func (rmp *RMProxy) GetRMEventHandler() handler.EventHandler {
	_ = "STUB: not implemented"
	return *new(handler.EventHandler)
}

func enqueueAndCheckFull(queue chan interface{}, ev interface{}) { _ = "STUB: not implemented"; return }

func (rmp *RMProxy) HandleEvent(ev interface{}) { _ = "STUB: not implemented"; return }

func NewRMProxy(schedulerEventHandler handler.EventHandler) *RMProxy {
	_ = "STUB: not implemented"
	return nil
}

func (rmp *RMProxy) StartService() { _ = "STUB: not implemented"; return }

func (rmp *RMProxy) handleUpdateResponseError(rmID string, err error) {
	_ = "STUB: not implemented"
	return
}

func (rmp *RMProxy) processAllocationUpdateEvent(event *rmevent.RMNewAllocationsEvent) {
	_ = "STUB: not implemented"
	return
}

// Done, notify channel

func (rmp *RMProxy) processApplicationUpdateEvent(event *rmevent.RMApplicationUpdateEvent) {
	_ = "STUB: not implemented"
	return
}

func (rmp *RMProxy) processRMReleaseAllocationEvent(event *rmevent.RMReleaseAllocationEvent) {
	_ = "STUB: not implemented"
	return
}

// Done, notify channel

func (rmp *RMProxy) triggerUpdateAllocation(rmID string, response *si.AllocationResponse) {
	_ = "STUB: not implemented"
	return
}

func (rmp *RMProxy) processRMRejectedAllocationEvent(event *rmevent.RMRejectedAllocationEvent) {
	_ = "STUB: not implemented"
	return
}

func (rmp *RMProxy) processRMNodeUpdateEvent(event *rmevent.RMNodeUpdateEvent) {
	_ = "STUB: not implemented"
	return
}

func (rmp *RMProxy) handleRMEvents() { _ = "STUB: not implemented"; return }

func (rmp *RMProxy) RegisterResourceManager(request *si.RegisterResourceManagerRequest, callback api.ResourceManagerCallback) (*si.RegisterResourceManagerResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// If this is a re-register we need to clean up first

// Add new RM.

// Wait from channel

// RM callback can optionally implement one or more scheduler plugin interfaces,
// register scheduler plugin if the callback implements any plugin interface

func (rmp *RMProxy) GetResourceManagerCallback(rmID string) api.ResourceManagerCallback {
	_ = "STUB: not implemented"
	return *new(api.ResourceManagerCallback)
}

func (rmp *RMProxy) UpdateAllocation(request *si.AllocationRequest) error {
	_ = "STUB: not implemented"
	return nil
}

// Update allocations

// Update releases

func (rmp *RMProxy) UpdateApplication(request *si.ApplicationRequest) error {
	_ = "STUB: not implemented"
	return nil
}

// Update New apps

// Update Remove apps

func (rmp *RMProxy) UpdateNode(request *si.NodeRequest) error {
	_ = "STUB: not implemented"
	return nil
}

// Triggers scheduler to reload configuration and apply the changes on-the-fly to the scheduler itself.
func (rmp *RMProxy) UpdateConfiguration(request *si.UpdateConfigurationRequest) error {
	_ = "STUB: not implemented"
	return nil
}

// Wait from channel

func (rmp *RMProxy) Stop() { _ = "STUB: not implemented"; return }
