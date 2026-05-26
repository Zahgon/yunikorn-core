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

package examples

import (
	"github.com/apache/yunikorn-core/pkg/locking"
	"github.com/apache/yunikorn-core/pkg/mock"
	"github.com/apache/yunikorn-scheduler-interface/lib/go/si"
)

// nolint:unused
type exampleRMCallback struct {
	mock.ResourceManagerCallback
	acceptedApplications map[string]bool
	rejectedApplications map[string]bool
	acceptedNodes        map[string]bool
	rejectedNodes        map[string]bool
	nodeAllocations      map[string][]*si.Allocation
	Allocations          map[string]*si.Allocation

	locking.RWMutex
}

// nolint:unused
func (m *exampleRMCallback) UpdateAllocation(response *si.AllocationResponse) error {
	_ = "STUB: not implemented"
	return nil
}

// nolint:unused
func (m *exampleRMCallback) UpdateApplication(response *si.ApplicationResponse) error {
	_ = "STUB: not implemented"
	return nil
}

// nolint:unused
func (m *exampleRMCallback) UpdateNode(response *si.NodeResponse) error {
	_ = "STUB: not implemented"
	return nil
}

// nolint:unused
func newExampleRMCallback() *exampleRMCallback { _ = "STUB: not implemented"; return nil }

//nolint:unused
func exampleOfRunYourOwnRM() {
	_ = "STUB: not implemented"
	// Start all tests
	return
}

// Setup queues

// Register RM

// Register a node

// Please note that RM id is very important, should not be empty, and remember always set it
// for ALL update request

// (IMPORTANT)
// Different from kubernetes, we need app for allocation ask. You can put all pod requests under the same app.
// app name can be anything non-empty. Partition name can be empty (and internally becomes "default").

// Refer to mock/rm_callback.go:109
// You need to check app accepted by scheduler before proceed.

// Send request
