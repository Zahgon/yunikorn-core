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
	"errors"

	"github.com/apache/yunikorn-core/pkg/common/configs"
	"github.com/apache/yunikorn-core/pkg/locking"
	"github.com/apache/yunikorn-core/pkg/scheduler/objects"
	"github.com/apache/yunikorn-core/pkg/webservice/dao"
)

// ErrorRejected is the standard error returned if placement has failed
var ErrorRejected = errors.New("application rejected: no placement rule matched")

type AppPlacementManager struct {
	rules   []rule
	queueFn func(string) *objects.Queue

	locking.RWMutex
}

func NewPlacementManager(rules []configs.PlacementRule, queueFunc func(string) *objects.Queue, silence bool) *AppPlacementManager {
	_ = "STUB: not implemented"
	return nil
}

// GetRulesDAO returns a list of RuleDAO objects of the configured rules
func (m *AppPlacementManager) GetRulesDAO() []*dao.RuleDAO { _ = "STUB: not implemented"; return nil }

// UpdateRules sets the rules for an active placement manager
func (m *AppPlacementManager) UpdateRules(rules []configs.PlacementRule) error {
	_ = "STUB: not implemented"
	return nil
}

// initialise the rules from a parsed config.
// If the silence flag is set to true, the function will not log.
func (m *AppPlacementManager) initialise(rules []configs.PlacementRule, silence bool) error {
	_ = "STUB: not implemented"
	return nil
}

// build temp list from new config

// all done manager is initialised

// PlaceApplication executes the rules for the passed in application.
// On success the queueName of the application is set to the queue the application wil run in.
// On failure the queueName is set to "" and an error is returned.
func (m *AppPlacementManager) PlaceApplication(app *objects.Application) error {
	_ = "STUB: not implemented"
	return nil
}

// if no queue found even after the last rule, try to place in the default queue

// get the queue object

// default queue exist

// no queue name next rule

// We have the recovery queue bail out: only if we are doing forced placement
// Recovery rule is last in the list. Recovery queue cannot be returned by other rules.
// We do not want to trigger any checks for this queue.

// queueName returned make sure ACL allows access and set the queueName in the app

// walk up the tree if the queue does not exist

// check if the queue exist

// Check if the user is allowed to submit to this queueName, if not next rule

// reset the queue name for the last rule in the chain

// Check if this final queue is a leaf queue, if not next rule

// reset the queue name for the last rule in the chain

// Check if the user is allowed to submit to this queueName, if not next rule

// reset the queue name for the last rule in the chain

// Check if the queue in Draining state, and if so, proceed to the next rule

// reset the queue name for the last rule in the chain

// we have a queue that allows submitting and can be created: app placed

// no more rules to check no queueName found reject placement

// Add the queue into the application, overriding what was submitted

// buildRules builds a new rule set based on the config.
// If the rule set is correct and can be used the new set is returned.
// If any error is encountered a nil array is returned and the error set.
// If the silence flag is set to true, the function will not log.
func buildRules(rules []configs.PlacementRule, silence bool) ([]rule, error) {
	_ = "STUB: not implemented"
	// empty list should result in a single "provided" rule
	return nil, nil
}

// build temp list from new config

// ensure the recovery rule is always present
