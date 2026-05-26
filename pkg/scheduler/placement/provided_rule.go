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

package placement

import (
	"github.com/apache/yunikorn-core/pkg/common/configs"
	"github.com/apache/yunikorn-core/pkg/scheduler/objects"
	"github.com/apache/yunikorn-core/pkg/webservice/dao"
)

// A rule to place an application based on the queue provided by the user on submission.
// If the queue provided is fully qualified, starts with "root.", the parent rule is skipped and the queue is created as
// provided. If the queue is not qualified all "." characters will be replaced and the parent rule run before making the
// queue name fully qualified.
type providedRule struct {
	basicRule
}

func (pr *providedRule) getName() string { _ = "STUB: not implemented"; return "" }

func (pr *providedRule) ruleDAO() *dao.RuleDAO { _ = "STUB: not implemented"; return nil }

func (pr *providedRule) initialise(conf configs.PlacementRule) error {
	_ = "STUB: not implemented"
	return nil
}

func (pr *providedRule) placeApplication(app *objects.Application, queueFn func(string) *objects.Queue) (string, error) {
	_ = "STUB: not implemented"
	// since this is the provided rule we must have a queue in the info already
	return "", nil
}

// before anything run the filter

// fully qualified queue, do not run the parent rule

// not fully qualified queue

// run the parent rule if set

// failed parent rule, fail this rule

// rule did not return a parent: this could be filter or create flag related

// check if this is a parent queue and qualify it

// if the parent queue exists it cannot be a leaf

// the parent is set from the rule otherwise set it to the root

// Make it a fully qualified queue

// Log the result before we check the create flag

// get the queue object

// if we cannot create the queue must exist
