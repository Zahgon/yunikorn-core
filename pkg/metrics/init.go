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
	"sync"

	"github.com/apache/yunikorn-core/pkg/locking"
)

const (
	// Namespace for all metrics inside the scheduler
	Namespace = "yunikorn"
	// SchedulerSubsystem - subsystem name used by scheduler
	SchedulerSubsystem = "scheduler"
	// EventSubsystem - subsystem name used by event cache
	EventSubsystem = "event"
	// MetricNameInvalidByteReplacement byte used to replace invalid bytes in prometheus metric names
	MetricNameInvalidByteReplacement = '_'
)

var once sync.Once
var m *Metrics

type Metrics struct {
	scheduler *SchedulerMetrics
	queues    map[string]*QueueMetrics
	event     *EventMetrics
	runtime   *RuntimeMetrics
	lock      locking.RWMutex
}

func init() {
	once.Do(func() {
		m = &Metrics{
			scheduler: InitSchedulerMetrics(),
			queues:    make(map[string]*QueueMetrics),
			event:     initEventMetrics(),
			lock:      locking.RWMutex{},
			runtime:   initRuntimeMetrics(),
		}
	})
}

func Reset() { _ = "STUB: not implemented"; return }

func GetSchedulerMetrics() *SchedulerMetrics { _ = "STUB: not implemented"; return nil }

func GetQueueMetrics(name string) *QueueMetrics { _ = "STUB: not implemented"; return nil }

func RemoveQueueMetrics(name string) { _ = "STUB: not implemented"; return }

func GetEventMetrics() *EventMetrics { _ = "STUB: not implemented"; return nil }

func GetRuntimeMetrics() *RuntimeMetrics {
	_ = "STUB: not implemented"

	// Format metric name based on the definition of metric name in prometheus, as per
	// https://prometheus.io/docs/concepts/data_model/#metric-names-and-labels
	return nil
}

func formatMetricName(metricName string) string { _ = "STUB: not implemented"; return "" }

// nolint: staticcheck
