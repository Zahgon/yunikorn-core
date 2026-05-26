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

import (
	"github.com/google/btree"

	"github.com/apache/yunikorn-core/pkg/locking"
)

var acceptUnreserved = func(node *Node) bool {
	return !node.IsReserved()
}

var acceptAll = func(node *Node) bool {
	return true
}

// NodeCollection represents a collection of nodes for a partition.
// Implementations of this interface must be internally synchronized to avoid data races.
type NodeCollection interface {
	AddNode(node *Node) error
	RemoveNode(nodeID string) *Node
	GetNode(nodeID string) *Node
	GetNodeCount() int
	GetNodes() []*Node
	GetNodeIterator() NodeIterator
	GetFullNodeIterator() NodeIterator
	SetNodeSortingPolicy(policy NodeSortingPolicy)
	GetNodeSortingPolicy() NodeSortingPolicy
}

type nodeRef struct {
	node      *Node   // node reference
	nodeScore float64 // node score
}

func (nr nodeRef) Less(than btree.Item) bool { _ = "STUB: not implemented"; return false }

type baseNodeCollection struct {
	Partition string // partition used with this collection

	// Private fields need protection
	nsp         NodeSortingPolicy   // node sorting policy
	nodes       map[string]*nodeRef // nodes assigned to this collection
	sortedNodes *btree.BTree        // nodes sorted by score

	unreservedIterator *treeIterator
	fullIterator       *treeIterator

	locking.RWMutex
}

func (nc *baseNodeCollection) scoreNode(node *Node) float64 { _ = "STUB: not implemented"; return 0 }

// Add a node to the collection by nodeID.
func (nc *baseNodeCollection) AddNode(node *Node) error { _ = "STUB: not implemented"; return nil }

// Node can be added to the system to allow processing of the allocations

// Remove a node from the collection by nodeID.
func (nc *baseNodeCollection) RemoveNode(nodeID string) *Node {
	_ = "STUB: not implemented"
	return nil
}

// Remove node from list of tracked nodes

// Get a node from the collection by nodeID.
func (nc *baseNodeCollection) GetNode(nodeID string) *Node { _ = "STUB: not implemented"; return nil }

// Get the count of nodes
func (nc *baseNodeCollection) GetNodeCount() int { _ = "STUB: not implemented"; return 0 }

// Return a list of nodes.
func (nc *baseNodeCollection) GetNodes() []*Node { _ = "STUB: not implemented"; return nil }

// Create an ordered node iterator for unreserved nodes based on the sort policy set for this collection.
// The iterator is nil if there are no unreserved nodes available.
func (nc *baseNodeCollection) GetNodeIterator() NodeIterator {
	_ = "STUB: not implemented"
	return *new(NodeIterator)
}

// Create an ordered node iterator for all nodes based on the sort policy set for this collection.
// The iterator is nil if there are no nodes available.
func (nc *baseNodeCollection) GetFullNodeIterator() NodeIterator {
	_ = "STUB: not implemented"
	return *new(NodeIterator)
}

func (nc *baseNodeCollection) cloneSortedNodes() *btree.BTree {
	_ = "STUB: not implemented"
	return nil
}

// Sets the node sorting policy.
func (nc *baseNodeCollection) SetNodeSortingPolicy(policy NodeSortingPolicy) {
	_ = "STUB: not implemented"
	return
}

// sortedNodes must be rebuilt since sort ordering is different

// Gets the node sorting policy.
func (nc *baseNodeCollection) GetNodeSortingPolicy() NodeSortingPolicy {
	_ = "STUB: not implemented"
	return *new(NodeSortingPolicy)
}

// Callback method triggered when a node is updated.
func (nc *baseNodeCollection) NodeUpdated(node *Node) { _ = "STUB: not implemented"; return }

// Create a new collection for the given partition.
func NewNodeCollection(partition string) NodeCollection {
	_ = "STUB: not implemented"
	return *new(NodeCollection)
}

// Degree=7 here is experimentally the most efficient for up to around 5k nodes
