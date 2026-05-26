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

type AllocationResultType int

const (
	None AllocationResultType = iota
	Allocated
	AllocatedReserved
	Reserved
	Unreserved
	Replaced
)

func (art AllocationResultType) String() string { _ = "STUB: not implemented"; return "" }

type AllocationResult struct {
	ResultType            AllocationResultType
	Request               *Allocation
	NodeID                string
	ReservedNodeID        string
	CancelledReservations int
}

func (ar *AllocationResult) String() string { _ = "STUB: not implemented"; return "" }

// newAllocatedAllocationResult creates a new allocation result for a new allocation.
func newAllocatedAllocationResult(nodeID string, request *Allocation) *AllocationResult {
	_ = "STUB: not implemented"
	return nil
}

// newReservedAllocationResult creates a new allocation result for reserving a node.
func newReservedAllocationResult(nodeID string, request *Allocation) *AllocationResult {
	_ = "STUB: not implemented"
	return nil
}

// newUnreservedAllocationResult creates a new allocation result for unreserving a node.
func newUnreservedAllocationResult(nodeID string, request *Allocation) *AllocationResult {
	_ = "STUB: not implemented"
	return nil
}

// newReplacedAllocationResult create a new allocation result for replaced allocations.
func newReplacedAllocationResult(nodeID string, request *Allocation) *AllocationResult {
	_ = "STUB: not implemented"
	return nil
}

// newAllocationResultInternal creates a new allocation result. It should not be called directly.
func newAllocationResultInternal(resultType AllocationResultType, nodeID string, request *Allocation) *AllocationResult {
	_ = "STUB: not implemented"
	return nil
}
