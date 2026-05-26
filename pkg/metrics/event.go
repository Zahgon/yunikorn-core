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

import "github.com/prometheus/client_golang/prometheus"

type EventMetrics struct {
	totalEventsCreated      prometheus.Gauge
	totalEventsChanneled    prometheus.Gauge
	totalEventsNotChanneled prometheus.Gauge
	totalEventsProcessed    prometheus.Gauge
	totalEventsStored       prometheus.Gauge
	totalEventsNotStored    prometheus.Gauge
	totalEventsCollected    prometheus.Gauge
}

func initEventMetrics() *EventMetrics { _ = "STUB: not implemented"; return nil }

// Reset all metrics that implement the Set functionality.
// Should only be used in tests
func (em *EventMetrics) Reset() { _ = "STUB: not implemented"; return }

func (em *EventMetrics) IncEventsCreated() { _ = "STUB: not implemented"; return }

func (em *EventMetrics) IncEventsChanneled() { _ = "STUB: not implemented"; return }

func (em *EventMetrics) IncEventsNotChanneled() { _ = "STUB: not implemented"; return }

func (em *EventMetrics) IncEventsProcessed() { _ = "STUB: not implemented"; return }

func (em *EventMetrics) IncEventsStored() { _ = "STUB: not implemented"; return }

func (em *EventMetrics) IncEventsNotStored() { _ = "STUB: not implemented"; return }

func (em *EventMetrics) AddEventsCollected(collectedEvents int) { _ = "STUB: not implemented"; return }
