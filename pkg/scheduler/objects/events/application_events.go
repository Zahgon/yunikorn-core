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
	"github.com/apache/yunikorn-scheduler-interface/lib/go/si"
)

type ApplicationEvents struct {
	eventSystem events.EventSystem
}

func (ae *ApplicationEvents) SendPlaceholderLargerEvent(taskGroup, appID, phAllocKey string, askRes, phRes *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

func (ae *ApplicationEvents) SendNewAllocationEvent(appID, allocKey string, allocated *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

func (ae *ApplicationEvents) SendNewAskEvent(appID, allocKey string, allocated *resources.Resource) {
	_ = "STUB: not implemented"
	return
}

func (ae *ApplicationEvents) SendRemoveAllocationEvent(appID, allocKey string, allocated *resources.Resource, terminationType si.TerminationType) {
	_ = "STUB: not implemented"
	return
}

func (ae *ApplicationEvents) SendRemoveAskEvent(appID, allocKey string, allocated *resources.Resource, detail si.EventRecord_ChangeDetail) {
	_ = "STUB: not implemented"
	return
}

func (ae *ApplicationEvents) SendNewApplicationEvent(appID string) {
	_ = "STUB: not implemented"
	return
}

func (ae *ApplicationEvents) SendRemoveApplicationEvent(appID string) {
	_ = "STUB: not implemented"
	return
}

func (ae *ApplicationEvents) SendStateChangeEvent(appID string, changeDetail si.EventRecord_ChangeDetail, eventInfo string) {
	_ = "STUB: not implemented"
	return
}

func (ae *ApplicationEvents) SendAppNotRunnableInQueueEvent(appID string) {
	_ = "STUB: not implemented"
	return
}

func (ae *ApplicationEvents) SendAppRunnableInQueueEvent(appID string) {
	_ = "STUB: not implemented"
	return
}

func (ae *ApplicationEvents) SendAppNotRunnableQuotaEvent(appID string) {
	_ = "STUB: not implemented"
	return
}

func (ae *ApplicationEvents) SendAppRunnableQuotaEvent(appID string) {
	_ = "STUB: not implemented"
	return
}

func NewApplicationEvents(es events.EventSystem) *ApplicationEvents {
	_ = "STUB: not implemented"
	return nil
}
