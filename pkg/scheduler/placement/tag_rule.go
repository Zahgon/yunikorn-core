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

// A rule to place an application based on the a tag on the application.
// The tag will be part of the application that is submitted. An application can have 0 or more tags.
// If the tag is present the value will be used as the queue name.
// NOTE: tags are normalised and only use lower case (not case sensitive)
type tagRule struct {
	basicRule
	tagName string
}

func (tr *tagRule) getName() string { _ = "STUB: not implemented"; return "" }

func (tr *tagRule) ruleDAO() *dao.RuleDAO { _ = "STUB: not implemented"; return nil }

func (tr *tagRule) initialise(conf configs.PlacementRule) error {
	_ = "STUB: not implemented"
	return nil
}

func (tr *tagRule) placeApplication(app *objects.Application, queueFn func(string) *objects.Queue) (string, error) {
	_ = "STUB: not implemented"
	// if the tag is not present we can skipp all other processing
	return "", nil
}

// before anything run the filter

// fully qualified queue, do not run the parent rule

// not fully qualified queue

// run the parent rule if set

// failed parent rule, fail this rule

// rule did not match: this could be filter or create flag related

// check if this is a parent queue and qualify it

// if the parent queue exists it cannot be a leaf

// the parent is set from the rule otherwise set it to the root

// Log the result before we check the create flag

// get the queue object

// if we cannot create the queue it must exist, rule does not match otherwise
