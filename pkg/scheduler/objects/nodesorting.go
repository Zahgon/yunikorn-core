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
	"github.com/apache/yunikorn-core/pkg/scheduler/policies"
)

type NodeSortingPolicy interface {
	PolicyType() policies.SortingPolicy
	ScoreNode(node *Node) float64
	ResourceWeights() map[string]float64
}

type binPackingNodeSortingPolicy struct {
	resourceWeights map[string]float64
}

type fairnessNodeSortingPolicy struct {
	resourceWeights map[string]float64
}

func (binPackingNodeSortingPolicy) PolicyType() policies.SortingPolicy {
	_ = "STUB: not implemented"
	return *new(policies.SortingPolicy)
}

func (fairnessNodeSortingPolicy) PolicyType() policies.SortingPolicy {
	_ = "STUB: not implemented"
	return *new(policies.SortingPolicy)
}

func absResourceUsage(node *Node, weights *map[string]float64) float64 {
	_ = "STUB: not implemented"
	return 0
}

func (p binPackingNodeSortingPolicy) ScoreNode(node *Node) float64 {
	_ = "STUB: not implemented"
	// choose most loaded node first (score == percentage free)
	return 0
}

func (p fairnessNodeSortingPolicy) ScoreNode(node *Node) float64 {
	_ = "STUB: not implemented"
	// choose least loaded node first (score == percentage used)
	return 0
}

func cloneWeights(source map[string]float64) map[string]float64 {
	_ = "STUB: not implemented"
	return nil
}

func (p binPackingNodeSortingPolicy) ResourceWeights() map[string]float64 {
	_ = "STUB: not implemented"
	return nil
}

func (p fairnessNodeSortingPolicy) ResourceWeights() map[string]float64 {
	_ = "STUB: not implemented"
	return nil
}

// Return a default set of resource weights if not otherwise specified.
func defaultResourceWeights() map[string]float64 { _ = "STUB: not implemented"; return nil }

func NewNodeSortingPolicy(policyType string, resourceWeights map[string]float64) NodeSortingPolicy {
	_ = "STUB: not implemented"
	return *new(NodeSortingPolicy)
}
