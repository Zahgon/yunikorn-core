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
	"github.com/looplab/fsm"

	"github.com/apache/yunikorn-scheduler-interface/lib/go/si"
)

const noTransition = "no transition"

// ----------------------------------
// application events
// ----------------------------------
type applicationEvent int

const (
	RunApplication applicationEvent = iota
	RejectApplication
	CompleteApplication
	FailApplication
	ExpireApplication
	ResumeApplication
)

const (
	EventNotNeeded = -1
)

func (ae applicationEvent) String() string { _ = "STUB: not implemented"; return "" }

// ----------------------------------
// application states
// ----------------------------------
type applicationState int

// Application states are used for filtering in the webservice handlers. Please check&update the logic as needed if the state machine is modified
const (
	New applicationState = iota
	Accepted
	Running
	Rejected
	Completing
	Completed
	Failing
	Failed
	Expired
	Resuming
)

var stateEvents = map[string]si.EventRecord_ChangeDetail{
	New.String():        si.EventRecord_APP_NEW,
	Accepted.String():   si.EventRecord_APP_ACCEPTED,
	Running.String():    si.EventRecord_APP_RUNNING,
	Rejected.String():   si.EventRecord_APP_REJECT,
	Completing.String(): si.EventRecord_APP_COMPLETING,
	Completed.String():  si.EventRecord_APP_COMPLETED,
	Failing.String():    si.EventRecord_APP_FAILING,
	Failed.String():     si.EventRecord_APP_FAILED,
	Resuming.String():   si.EventRecord_APP_RESUMING,
	Expired.String():    si.EventRecord_APP_EXPIRED,
}

func (as applicationState) String() string { _ = "STUB: not implemented"; return "" }

func eventDesc() fsm.Events { _ = "STUB: not implemented"; return *new(fsm.Events) }

// The state machine is tightly tied to the Application object.
//
// The first argument must always be an Application and if there is a second,
// that must be a string. If this precondition is not met, a runtime panic
// will occur.
//
//nolint:funlen
func callbacks() fsm.Callbacks { _ = "STUB: not implemented"; return *new(fsm.Callbacks) }

//nolint:errcheck

//nolint:errcheck

//nolint:errcheck

//nolint:errcheck
// only updated queue metrics because scheduler metrics are increased only for submission count

//nolint:errcheck

//nolint:errcheck
// only updated queue metrics because scheduler metrics are increased only for submission count

//nolint:errcheck

// No rejected message when use app.HandleApplicationEvent(RejectApplication)

//nolint:errcheck

//nolint:errcheck

//nolint:errcheck

//nolint:errcheck

//nolint:errcheck

//nolint:errcheck

//nolint:errcheck

//nolint:errcheck

//nolint:errcheck

//nolint:errcheck

//nolint:errcheck

func NewAppState() *fsm.FSM { _ = "STUB: not implemented"; return nil }
