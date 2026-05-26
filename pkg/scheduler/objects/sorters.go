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
	"github.com/apache/yunikorn-core/pkg/common/resources"
	"github.com/apache/yunikorn-core/pkg/scheduler/policies"
)

func sortQueue(queues []*Queue, fairMaxResources []*resources.Resource, sortType policies.SortPolicy, considerPriority bool) {
	_ = "STUB: not implemented"
	return
}

func sortQueuesByPriority(queues []*Queue) { _ = "STUB: not implemented"; return }

func sortQueuesByPriorityAndFairness(queues []*Queue, fairMaxResources []*resources.Resource) {
	_ = "STUB: not implemented"
	return
}

func sortQueuesByFairnessAndPriority(queues []*Queue, fairMaxResources []*resources.Resource) {
	_ = "STUB: not implemented"
	return
}

func sortApplications(apps map[string]*Application, sortType policies.SortPolicy, considerPriority bool, globalResource *resources.Resource) []*Application {
	_ = "STUB: not implemented"
	return nil
}

func sortApplicationsByFairnessAndPriority(sortedApps []*Application, globalResource *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

func sortApplicationsByPriorityAndFairness(sortedApps []*Application, globalResource *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

func sortApplicationsBySubmissionTimeAndPriority(sortedApps []*Application) {
	_ = "STUB: not implemented"
	return
}

func sortApplicationsByPriorityAndSubmissionTime(sortedApps []*Application) {
	_ = "STUB: not implemented"
	return
}

func filterOnPendingResources(apps map[string]*Application) []*Application {
	_ = "STUB: not implemented"
	return nil
}

// Only look at app when pending-res > 0
