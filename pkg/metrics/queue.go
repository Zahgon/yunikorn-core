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

package metrics

import (
	"github.com/prometheus/client_golang/prometheus"

	"github.com/apache/yunikorn-core/pkg/common/resources"
	"github.com/apache/yunikorn-core/pkg/locking"
)

const (
	AppNew        = "new"
	AppAccepted   = "accepted"
	AppRunning    = "running"
	AppFailing    = "failing"
	AppFailed     = "failed"
	AppRejected   = "rejected"
	AppResuming   = "resuming"
	AppCompleting = "completing"
	AppCompleted  = "completed"
	AppExpired    = "expired"

	ContainerReleased  = "released"
	ContainerAllocated = "allocated"
	ContainerRejected  = "rejected"

	QueueGuaranteed     = "guaranteed"
	QueueMax            = "max"
	QueuePending        = "pending"
	QueuePreempting     = "preempting"
	QueueMaxRunningApps = "maxRunningApps"
)

// QueueMetrics to declare queue metrics
type QueueMetrics struct {
	appMetrics           *prometheus.GaugeVec
	containerMetrics     *prometheus.CounterVec
	resourceMetricsLabel *prometheus.GaugeVec
	// Track known resource types
	knownResourceTypes map[string]struct{}
	lock               locking.Mutex
}

// InitQueueMetrics to initialize queue metrics
func InitQueueMetrics(name string) *QueueMetrics { _ = "STUB: not implemented"; return nil }

// Register the metrics

// registration might be failed if queue name is not valid
// metrics name must be complied with regex: [a-zA-Z_:][a-zA-Z0-9_:]*,
// queue name regex: ^[a-zA-Z0-9_-]{1,64}$

func (m *QueueMetrics) UnregisterMetrics() { _ = "STUB: not implemented"; return }

// Unregister the metrics

func (m *QueueMetrics) incQueueApplications(state string) { _ = "STUB: not implemented"; return }

func (m *QueueMetrics) decQueueApplications(state string) { _ = "STUB: not implemented"; return }

func (m *QueueMetrics) setQueueResource(state string, resourceName string, value float64) {
	_ = "STUB: not implemented"
	return
}

func (m *QueueMetrics) Reset() { _ = "STUB: not implemented"; return }

func (m *QueueMetrics) IncQueueApplicationsRunning() { _ = "STUB: not implemented"; return }

func (m *QueueMetrics) DecQueueApplicationsRunning() { _ = "STUB: not implemented"; return }

func (m *QueueMetrics) GetQueueApplicationsRunning() (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (m *QueueMetrics) IncQueueApplicationsNew() { _ = "STUB: not implemented"; return }

func (m *QueueMetrics) DecQueueApplicationsNew() { _ = "STUB: not implemented"; return }

func (m *QueueMetrics) GetQueueApplicationsNew() (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (m *QueueMetrics) IncQueueApplicationsAccepted() { _ = "STUB: not implemented"; return }

func (m *QueueMetrics) DecQueueApplicationsAccepted() { _ = "STUB: not implemented"; return }

func (m *QueueMetrics) GetQueueApplicationsAccepted() (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (m *QueueMetrics) IncQueueApplicationsRejected() { _ = "STUB: not implemented"; return }

func (m *QueueMetrics) GetQueueApplicationsRejected() (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (m *QueueMetrics) IncQueueApplicationsResuming() { _ = "STUB: not implemented"; return }

func (m *QueueMetrics) DecQueueApplicationsResuming() { _ = "STUB: not implemented"; return }

func (m *QueueMetrics) GetQueueApplicationsResuming() (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (m *QueueMetrics) IncQueueApplicationsFailing() { _ = "STUB: not implemented"; return }

func (m *QueueMetrics) DecQueueApplicationsFailing() { _ = "STUB: not implemented"; return }

func (m *QueueMetrics) GetQueueApplicationsFailing() (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (m *QueueMetrics) IncQueueApplicationsFailed() { _ = "STUB: not implemented"; return }

func (m *QueueMetrics) GetQueueApplicationsFailed() (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (m *QueueMetrics) IncQueueApplicationsCompleting() { _ = "STUB: not implemented"; return }

func (m *QueueMetrics) DecQueueApplicationsCompleting() { _ = "STUB: not implemented"; return }

func (m *QueueMetrics) GetQueueApplicationsCompleting() (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (m *QueueMetrics) IncQueueApplicationsCompleted() { _ = "STUB: not implemented"; return }

func (m *QueueMetrics) GetQueueApplicationsCompleted() (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (m *QueueMetrics) IncAllocatedContainer() { _ = "STUB: not implemented"; return }

func (m *QueueMetrics) IncReleasedContainer() { _ = "STUB: not implemented"; return }

func (m *QueueMetrics) AddReleasedContainers(value int) { _ = "STUB: not implemented"; return }

func (m *QueueMetrics) UpdateQueueResourceMetrics(state string, newResources map[string]resources.Quantity) {
	_ = "STUB: not implemented"
	return
}

// Iterate over new resource types and set their values

// Add new resources to the known list

// Emit old resource types that are missing in the new collection with zero

func (m *QueueMetrics) SetQueueAllocatedResourceMetrics(resourceName string, value float64) {
	_ = "STUB: not implemented"
	return
}

func (m *QueueMetrics) SetQueuePendingResourceMetrics(resourceName string, value float64) {
	_ = "STUB: not implemented"
	return
}

func (m *QueueMetrics) SetQueuePreemptingResourceMetrics(resourceName string, value float64) {
	_ = "STUB: not implemented"
	return
}

func (m *QueueMetrics) SetQueueMaxRunningAppsMetrics(value uint64) {
	_ = "STUB: not implemented"
	return
}
