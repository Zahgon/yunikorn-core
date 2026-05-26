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

package mock

import (
	"github.com/apache/yunikorn-core/pkg/events"
	"github.com/apache/yunikorn-scheduler-interface/lib/go/si"
)

type EventSystem struct {
	Events  []*si.EventRecord
	enabled bool
}

func (m *EventSystem) CreateEventStream(_ string, _ uint64) *events.EventStream {
	_ = "STUB: not implemented"
	return nil
}

func (m *EventSystem) RemoveStream(_ *events.EventStream) { _ = "STUB: not implemented"; return }

func (m *EventSystem) AddEvent(event *si.EventRecord) { _ = "STUB: not implemented"; return }

func (m *EventSystem) StartService() { _ = "STUB: not implemented"; return }

func (m *EventSystem) Stop() { _ = "STUB: not implemented"; return }

func (m *EventSystem) Reset() { _ = "STUB: not implemented"; return }

func (m *EventSystem) GetEventsFromID(uint64, uint64) ([]*si.EventRecord, uint64, uint64) {
	_ = "STUB: not implemented"
	return nil, 0, 0
}

func (m *EventSystem) IsEventTrackingEnabled() bool { _ = "STUB: not implemented"; return false }

func (m *EventSystem) GetEventStreams() []events.EventStreamData {
	_ = "STUB: not implemented"
	return nil
}

func NewEventSystem() *EventSystem { _ = "STUB: not implemented"; return nil }

func NewEventSystemDisabled() *EventSystem { _ = "STUB: not implemented"; return nil }
