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

package main

import (
	"context"

	"github.com/apache/yunikorn-scheduler-interface/lib/go/si"
)

type SimpleScheduler struct {
	si.UnimplementedSchedulerServer
}

func (scheduler *SimpleScheduler) Run(endpoint string) {
	_ = "STUB: not implemented"
	// Create gRPC servers
	return
}

func newSchedulerServer() si.SchedulerServer {
	_ = "STUB: not implemented"
	return *new(si.SchedulerServer)
}

func (scheduler *SimpleScheduler) RegisterResourceManager(ctx context.Context, in *si.RegisterResourceManagerRequest) (*si.RegisterResourceManagerResponse, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (scheduler *SimpleScheduler) UpdateAllocation(conn si.Scheduler_UpdateAllocationServer) error {
	_ = "STUB: not implemented"
	return nil
}

// exit if context is done
// or continue

// receive data from stream

// return will close stream from server side

// Send response to stream

func (scheduler *SimpleScheduler) UpdateApplication(conn si.Scheduler_UpdateApplicationServer) error {
	_ = "STUB: not implemented"
	return nil
}

// exit if context is done
// or continue

// receive data from stream

// return will close stream from server side

// Send response to stream

func (scheduler *SimpleScheduler) UpdateNode(conn si.Scheduler_UpdateNodeServer) error {
	_ = "STUB: not implemented"
	return nil
}

// exit if context is done
// or continue

// receive data from stream

// return will close stream from server side

// Send response to stream
