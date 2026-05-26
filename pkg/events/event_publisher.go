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
)

// stores the push event internal
var defaultPushEventInterval = 2 * time.Second

type EventPublisher struct {
	store             *EventStore
	pushEventInterval time.Duration
	stop              chan struct{}
}

func CreateShimPublisher(store *EventStore) *EventPublisher { _ = "STUB: not implemented"; return nil }

func (sp *EventPublisher) StartService() { _ = "STUB: not implemented"; return }

func (sp *EventPublisher) Stop() { _ = "STUB: not implemented"; return }

func (sp *EventPublisher) getEventStore() *EventStore { _ = "STUB: not implemented"; return nil }
