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
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/apache/yunikorn-core/pkg/locking"
)

const (
	SchedulingError = "error"

	SortingApp   = "app"
	SortingQueue = "queue"

	NodeActive         = "active"
	NodeDraining       = "draining"
	NodeDecommissioned = "decommissioned"
)

var resourceUsageRangeBuckets = []string{
	"[0,10%]",
	"(10%,20%]",
	"(20%,30%]",
	"(30%,40%]",
	"(40%,50%]",
	"(50%,60%]",
	"(60%,70%]",
	"(70%,80%]",
	"(80%,90%]",
	"(90%,100%]",
}

// SchedulerMetrics to declare scheduler metrics
type SchedulerMetrics struct {
	containerAllocation   *prometheus.CounterVec
	applicationSubmission *prometheus.CounterVec
	application           *prometheus.GaugeVec
	node                  *prometheus.GaugeVec
	nodeResourceUsage     map[string]*prometheus.GaugeVec
	schedulingLatency     prometheus.Histogram
	schedulingCycle       prometheus.Histogram
	sortingLatency        *prometheus.HistogramVec
	tryNodeLatency        prometheus.Histogram
	tryPreemptionLatency  prometheus.Histogram
	tryNodeEvaluation     prometheus.Histogram
	lock                  locking.RWMutex
}

// InitSchedulerMetrics to initialize scheduler metrics
func InitSchedulerMetrics() *SchedulerMetrics { _ = "STUB: not implemented"; return nil }

// Note: This map might be updated at runtime

// start from 0.1ms

// start from 0.1ms

// Register the metrics

// Reset all metrics that implement the Reset functionality.
// should only be used in tests
func (m *SchedulerMetrics) Reset() { _ = "STUB: not implemented"; return }

func SinceInSeconds(start time.Time) float64 { _ = "STUB: not implemented"; return 0 }

func (m *SchedulerMetrics) ObserveSchedulingLatency(start time.Time) {
	_ = "STUB: not implemented"
	return
}

func (m *SchedulerMetrics) ObserveSchedulingCycle(start time.Time) {
	_ = "STUB: not implemented"
	return
}

func (m *SchedulerMetrics) ObserveAppSortingLatency(start time.Time) {
	_ = "STUB: not implemented"
	return
}

func (m *SchedulerMetrics) ObserveQueueSortingLatency(start time.Time) {
	_ = "STUB: not implemented"
	return
}

func (m *SchedulerMetrics) ObserveTryNodeLatency(start time.Time) {
	_ = "STUB: not implemented"
	return
}

func (m *SchedulerMetrics) ObserveTryNodeEvaluation(start time.Time) {
	_ = "STUB: not implemented"
	return
}

func (m *SchedulerMetrics) ObserveTryPreemptionLatency(start time.Time) {
	_ = "STUB: not implemented"
	return
}

func (m *SchedulerMetrics) AddAllocatedContainers(value int) { _ = "STUB: not implemented"; return }

func (m *SchedulerMetrics) getAllocatedContainers() (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (m *SchedulerMetrics) AddReleasedContainers(value int) { _ = "STUB: not implemented"; return }

func (m *SchedulerMetrics) getReleasedContainers() (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (m *SchedulerMetrics) AddRejectedContainers(value int) { _ = "STUB: not implemented"; return }

func (m *SchedulerMetrics) IncSchedulingError() { _ = "STUB: not implemented"; return }

func (m *SchedulerMetrics) GetSchedulingErrors() (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (m *SchedulerMetrics) IncTotalApplicationsNew() { _ = "STUB: not implemented"; return }

func (m *SchedulerMetrics) GetTotalApplicationsNew() (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (m *SchedulerMetrics) IncTotalApplicationsAccepted() { _ = "STUB: not implemented"; return }

func (m *SchedulerMetrics) GetTotalApplicationsAccepted() (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (m *SchedulerMetrics) IncTotalApplicationsRejected() { _ = "STUB: not implemented"; return }

func (m *SchedulerMetrics) GetTotalApplicationsRejected() (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (m *SchedulerMetrics) IncTotalApplicationsRunning() { _ = "STUB: not implemented"; return }

func (m *SchedulerMetrics) DecTotalApplicationsRunning() { _ = "STUB: not implemented"; return }

func (m *SchedulerMetrics) GetTotalApplicationsRunning() (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (m *SchedulerMetrics) IncTotalApplicationsFailing() { _ = "STUB: not implemented"; return }

func (m *SchedulerMetrics) DecTotalApplicationsFailing() { _ = "STUB: not implemented"; return }

func (m *SchedulerMetrics) IncTotalApplicationsFailed() { _ = "STUB: not implemented"; return }

func (m *SchedulerMetrics) IncTotalApplicationsCompleting() { _ = "STUB: not implemented"; return }

func (m *SchedulerMetrics) DecTotalApplicationsCompleting() { _ = "STUB: not implemented"; return }

func (m *SchedulerMetrics) IncTotalApplicationsResuming() { _ = "STUB: not implemented"; return }

func (m *SchedulerMetrics) DecTotalApplicationsResuming() { _ = "STUB: not implemented"; return }

func (m *SchedulerMetrics) GetTotalApplicationsResuming() (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (m *SchedulerMetrics) IncTotalApplicationsCompleted() { _ = "STUB: not implemented"; return }

func (m *SchedulerMetrics) GetTotalApplicationsCompleted() (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (m *SchedulerMetrics) IncActiveNodes() { _ = "STUB: not implemented"; return }

func (m *SchedulerMetrics) DecActiveNodes() { _ = "STUB: not implemented"; return }

func (m *SchedulerMetrics) IncFailedNodes() { _ = "STUB: not implemented"; return }

func (m *SchedulerMetrics) DecFailedNodes() { _ = "STUB: not implemented"; return }

func (m *SchedulerMetrics) GetFailedNodes() (int, error) { _ = "STUB: not implemented"; return 0, nil }

func (m *SchedulerMetrics) SetNodeResourceUsage(resourceName string, rangeIdx int, value float64) {
	_ = "STUB: not implemented"
	return
}

func (m *SchedulerMetrics) IncDrainingNodes() { _ = "STUB: not implemented"; return }

func (m *SchedulerMetrics) DecDrainingNodes() { _ = "STUB: not implemented"; return }

func (m *SchedulerMetrics) GetDrainingNodes() (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func (m *SchedulerMetrics) IncTotalDecommissionedNodes() { _ = "STUB: not implemented"; return }
