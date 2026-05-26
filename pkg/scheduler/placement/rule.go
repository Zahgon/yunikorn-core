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

// Interface that all placement rules need to implement.
type rule interface {
	// Initialise the rule from the configuration.
	// An error may only be returned if the configuration is not correct.
	initialise(conf configs.PlacementRule) error

	// Execute the rule and return the queue getName the application is placed in.
	// Returns the fully qualified queue getName if the rule finds a queue or an empty string if the rule did not match.
	// The error must only be set if there is a failure while executing the rule not if the rule did not match.
	placeApplication(app *objects.Application, queueFn func(string) *objects.Queue) (string, error)

	// Return the getName of the rule which is defined in the rule.
	// The basicRule provides a "unnamed rule" implementation.
	getName() string

	// Return the parent rule.
	// This method is implemented in the basicRule which each rule must be based on.
	getParent() rule

	// Returns the rule in a form that can be exposed via the REST api
	// This method is implemented in the basicRule which each rule must be based on.
	ruleDAO() *dao.RuleDAO
}

// Basic structure that every placement rule uses.
// The rules themselves should include the basicRule struct.
// Linter does not pick up on the usage in the implementation(s).
//
//nolint:structcheck
type basicRule struct {
	create bool
	parent rule
	filter Filter
}

// getParent gets the parent rule used in testing only.
// Should not be implemented in rules.
func (r *basicRule) getParent() rule { _ = "STUB: not implemented"; return *new(rule) }

const unnamedRuleName = "unnamed rule"

// getName returns the name if not overwritten by the rule.
// Marked as nolint as rules should override this.
//
//nolint:unused
func (r *basicRule) getName() string { _ = "STUB: not implemented"; return "" }

// ruleDAO returns the RuleDAO object if not overwritten by the rule.
// Marked as nolint as rules should override this.
//
//nolint:unused
func (r *basicRule) ruleDAO() *dao.RuleDAO { _ = "STUB: not implemented"; return nil }

// newRule creates a new rule based on the getName of the rule requested. The rule is initialised with the configuration
// and can be used directly.
// Note that the recoveryRule should not be added to the list as it is an internal rule only that should not be part of
// the configuration.
func newRule(conf configs.PlacementRule) (rule, error) {
	_ = "STUB: not implemented"
	// create the rule from the config
	return *new(rule), nil
}

// create the new rule fail if the name is unknown

// rule that uses the user's name as the queue

// rule that uses a fixed queue name

// rule that uses the queue provided on submit

// rule that uses a tag from the application (like namespace)

// recovery rule must not be specified in the config

// test rule not to be used outside of testing code

// initialise the rule: do not expect the rule to log errors

// Normalise the rule name from the config.
// We do not have to check all possible permutations for capitalisation, just a lower case match.
func normalise(name string) string { _ = "STUB: not implemented"; return "" }

// Replace all dots in the generated queue name before making it a fully qualified name.
func replaceDot(name string) string { _ = "STUB: not implemented"; return "" }
