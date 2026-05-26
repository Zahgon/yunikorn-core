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

package events

import (
	"github.com/apache/yunikorn-core/pkg/common/resources"
	"github.com/apache/yunikorn-core/pkg/events"
)

type NodeEvents struct {
	eventSystem events.EventSystem
}

func (n *NodeEvents) SendNodeAddedEvent(nodeID string, capacity *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

func (n *NodeEvents) SendNodeRemovedEvent(nodeID string) { _ = "STUB: not implemented"; return }

func (n *NodeEvents) SendAllocationAddedEvent(nodeID, allocKey string, res *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

func (n *NodeEvents) SendAllocationRemovedEvent(nodeID, allocKey string, res *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

func (n *NodeEvents) SendNodeSchedulableChangedEvent(nodeID string, ready bool) {
	_ = "STUB: not implemented"
	return
}

func (n *NodeEvents) SendNodeCapacityChangedEvent(nodeID string, total *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

func (n *NodeEvents) SendNodeOccupiedResourceChangedEvent(nodeID string, occupied *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

func (n *NodeEvents) SendReservedEvent(nodeID string, res *resources.Resource, askID string) {
	_ = "STUB: not implemented"
	return
}

func (n *NodeEvents) SendUnreservedEvent(nodeID string, res *resources.Resource, askID string) {
	_ = "STUB: not implemented"
	return
}

func NewNodeEvents(evt events.EventSystem) *NodeEvents { _ = "STUB: not implemented"; return nil }
