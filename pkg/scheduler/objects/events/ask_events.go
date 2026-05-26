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
	"time"

	"golang.org/x/time/rate"

	"github.com/apache/yunikorn-core/pkg/common/resources"
	"github.com/apache/yunikorn-core/pkg/events"
)

// AskEvents Request-specific events. These events are of REQUEST type, so they are eventually sent to the respective pods in K8s.
type AskEvents struct {
	eventSystem      events.EventSystem
	predicateLimiter *rate.Limiter
	reqNodeLimiter   *rate.Limiter
}

func (ae *AskEvents) SendRequestExceedsQueueHeadroom(allocKey, appID string, headroom, allocatedResource *resources.Resource, queuePath string) {
	_ = "STUB: not implemented"
	return
}

func (ae *AskEvents) SendRequestFitsInQueue(allocKey, appID, queuePath string, allocatedResource *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

func (ae *AskEvents) SendRequestExceedsUserQuota(allocKey, appID string, headroom, allocatedResource *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

func (ae *AskEvents) SendRequestFitsInUserQuota(allocKey, appID string, allocatedResource *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

func (ae *AskEvents) SendPredicatesFailed(allocKey, appID string, predicateErrors map[string]int, allocatedResource *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

// make sure we always have the same string regardless of iteration order

// example: "node(s) had taints that the pod didn't tolerate (5x);"

func (ae *AskEvents) SendRequiredNodePreemptionFailed(allocKey, appID, node string, allocatedResource *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

func (ae *AskEvents) SendPreemptedByScheduler(allocKey, appID, preemptorAllocKey, preemptorAppId, preemptorQueuePath string, allocatedResource *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

func (ae *AskEvents) SendPreemptedByQuotaChange(allocKey, appID, queuePath string, allocatedResource *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

func NewAskEvents(evt events.EventSystem) *AskEvents { _ = "STUB: not implemented"; return nil }

func newAskEventsWithRate(evt events.EventSystem, interval time.Duration, burst int) *AskEvents {
	_ = "STUB: not implemented"
	return nil
}
