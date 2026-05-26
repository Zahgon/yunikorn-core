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

package configs

import (
	"math"
	"regexp"
	"time"

	"github.com/apache/yunikorn-core/pkg/common/resources"
)

const (
	RootQueue        = "root"
	DOT              = "."
	DotReplace       = "_dot_"
	DefaultPartition = "default"

	// constants defining the names for properties
	ApplicationSortPolicy                    = "application.sort.policy"
	ApplicationSortPriority                  = "application.sort.priority"
	ApplicationUnschedulableAsksBackoff      = "application.unschedasks.backoff"
	ApplicationUnschedulableAsksBackoffDelay = "application.unschedasks.backoff.delay"
	PriorityPolicy                           = "priority.policy"
	PriorityOffset                           = "priority.offset"
	PreemptionPolicy                         = "preemption.policy"
	PreemptionDelay                          = "preemption.delay"
	QuotaPreemptionDelay                     = "quota.preemption.delay"

	// app sort priority values
	ApplicationSortPriorityEnabled  = "enabled"
	ApplicationSortPriorityDisabled = "disabled"

	// placement rule validation
	placementOK placementPathCheckResult = iota
	errNonExistingQueue
	errQueueNotLeaf
	errLastQueueLeaf
)

// MinPriority and MaxPriority used in offset calculations. K8s uses an int32 value for priorities, internal calculations
// use int64.
var MinPriority int32 = math.MinInt32
var MaxPriority int32 = math.MaxInt32

// DefaultQuotaPreemptionDelay is 0, no quota preemption by default
var DefaultQuotaPreemptionDelay time.Duration = 0

// DefaultPreemptionDelay is 30 seconds, guaranteed resources must be set to trigger preemption
var DefaultPreemptionDelay = 30 * time.Second
var DefaultAskBackOffDelay = 30 * time.Second

// QueueNameRegExp to validate the name of a queue.
// A queue can be a username with the dot replaced. Most systems allow a 32 character username.
// The queue name must thus allow for at least that length with the replacement of dots.
var QueueNameRegExp = regexp.MustCompile(`^[a-zA-Z0-9_:#/@-]{1,64}$`)

// UserRegExp to validate a username. Systems allow different things POSIX is the base, but we need to be lenient and allow more.
// A username must start with a letter(uppercase or lowercase), followed by any number of letter(uppercase or lowercase),
// digits, ':', '#', '/', '_', '.', '@', '-', and may end with '$'.
// This supports OIDC compliant names.
var UserRegExp = regexp.MustCompile(`^[_a-zA-Z][a-zA-Z0-9:#/_.@-]*[$]?$`)

// GroupRegExp is similar to UserRegExp, groups have a slightly more restrictive regexp (no # / @ or $ at the end)
var GroupRegExp = regexp.MustCompile(`^[_a-zA-Z][a-zA-Z0-9:_.-]*$`)

// SpecialRegExp matches all characters that make a name different from a regexp
var SpecialRegExp = regexp.MustCompile(`[\^$*+?()\[{}|]`)

// RuleNameRegExp as rule names must map to a go identifier check that regexp only
var RuleNameRegExp = regexp.MustCompile(`^[_a-zA-Z][a-zA-Z0-9_]*$`)

type placementPathCheckResult int

type placementStaticPath struct {
	path           string
	ruleChain      string
	create         bool
	hasDynamicPart bool
	ruleNo         int
}

// Check the ACL
func checkACL(acl string) error {
	_ = "STUB: not implemented"
	// trim any white space
	return nil
}

// handle special cases: deny and wildcard

// should have no more than two groups defined

func checkQueueResource(cur QueueConfig, parentM *resources.Resource) (*resources.Resource, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func checkLimitResource(cur QueueConfig, parentUserLimits, parentGroupLimits map[string]*resources.Resource) error {
	_ = "STUB: not implemented"
	return nil
}

// Carry forward (populate) the parent limit settings to the next level

// compare user & group limit setting between the current queue and parent queue

// Is user limit setting exists?

// Is group limit setting exists?

// Override with min resource

// traverse child queues

func checkQueueMaxApplications(cur QueueConfig) error { _ = "STUB: not implemented"; return nil }

func checkLimitMaxApplications(cur QueueConfig, parentUserLimits, parentGroupLimits map[string]uint64) error {
	_ = "STUB: not implemented"
	return nil
}

// Carry forward (populate) the parent limit settings to the next level

// compare user & group limit setting between the current queue and parent queue

// Is user limit setting exists?

// Is user limit setting exists?

// traverse child queues

func checkResourceConfig(cur QueueConfig) (*resources.Resource, *resources.Resource, error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

// Check the placement rules for correctness
func checkPlacementRules(partition *PartitionConfig) error {
	_ = "STUB: not implemented"
	// return if nothing defined
	return nil
}

// top level rule checks, parents are called recursively

func checkQueueHierarchyForPlacement(path []string, create, hasDynamicPart bool, conf []QueueConfig, parentConf *QueueConfig) (placementPathCheckResult, string) {
	_ = "STUB: not implemented"
	return *new(placementPathCheckResult), ""
}

// no more queues in the configuration

// path in the hierarchy is shorter, but the last queue is a leaf

// queue not found on this level

// the "fixed" rule is followed by other rules like tag, user, etc. (root.dev.<user>),
// which means that the "fixed" part must point to a parent

// Check the specific rule for syntax.
// The create flag is checked automatically by the config parser and is not checked.
func checkPlacementRule(rule PlacementRule) error {
	_ = "STUB: not implemented"
	// name must be valid go as it normally maps 1:1 to an object
	return nil
}

// check the parent rule

// check filter if given

// Check the filter for syntax issues
// Trickery for the regexp part to make sure we filter out just a name and do not see it as a regexp.
// If the list is 1 item check if it is a valid user, then compile as a regexp and check for regexp characters.
// Each check must pass.
// If the list is more than one item we see all as a name and ignore anything that does not comply when initialising the filter.
func checkPlacementFilter(filter Filter) error {
	_ = "STUB: not implemented"
	// empty (equals allow) or the literal "allow" or "deny" (case insensitive)
	return nil
}

// check users and groups: as long as we have 1 good entry we accept it and continue
// anything that does not parse in a list of users is ignored (like ACL list)

// for a length of 1 we could either have regexp or username

// if it is not a user name it must be a regexp
// two step check: first compile if that fails it is

// for a length of 1 we could either have regexp or groupname

// if it is not a group name it must be a regexp

// Check a single limit entry
func checkLimit(limit Limit, existingUserName map[string]bool, existingGroupName map[string]bool, queue *QueueConfig) error {
	_ = "STUB: not implemented"
	return nil
}

// The user without wildcard should not happen after the wildcard user
// It means the wildcard for user should be the last item for limits object list which including the username,
// and we should only set one wildcard user for all limits

// The group without wildcard should not happen after the wildcard group
// It means the wildcard for group should be the last item for limits object list which including the group name,
// and we should only set one wildcard group for all limits

// Specifying a wildcard for the group limit sets a cumulative limit for all users in that queue.
// If there is no specific group mentioned the wildcard group limit would thus be the same as the queue limit.
// For that reason we do not allow specifying only one group limit that is using the wildcard.
// There must be at least one limit with a group name defined.

// check the resource (if defined)

// at least some resource should be not null

// If queue is RootQueue, the queue.Resources.Max will be null, we don't need to check for root queue
// But we may need to check the root resource during loading the config and after partition resource loading when update node

// Check the defined limits list
func checkLimits(limits []Limit, obj string, queue *QueueConfig) error {
	_ = "STUB: not implemented"
	// return if nothing defined
	return nil
}

// walk over the list of limits

func checkLimitsStructure(partitionConfig *PartitionConfig) error {
	_ = "STUB: not implemented"
	return nil
}

// if root queue limits not defined, apply partition limits

// Check for global policy
func checkNodeSortingPolicy(partition *PartitionConfig) error {
	_ = "STUB: not implemented"
	// get the policy
	return nil
}

// Defined polices.

// Check the queue names configured for compliance and uniqueness
// - no duplicate names at each branched level in the tree
// - queue name is alphanumeric (case ignore) with - and _
// - queue name is maximum 64 char long
func checkQueues(queue *QueueConfig, level int) error {
	_ = "STUB: not implemented"
	// check the ACLs (if defined)
	return nil
}

// check the limits for this child (if defined)

// check this level for name compliance and uniqueness

// recurse into the depth if this level passed

func IsQueueNameValid(queueName string) error { _ = "STUB: not implemented"; return nil }

// Check the structure of the queue in the config:
// - exactly 1 root queue, added if missing
// - the parent flag is set on queues that are missing it
// - no duplicates at each level
// - name must comply with regexp
func checkQueuesStructure(partition *PartitionConfig) error { _ = "STUB: not implemented"; return nil }

// handle no root queue cases

// multiple or no top level queues: insert the root queue

// A single queue at the top must be the root queue, if not insert it

// make sure root is a parent

// insert the root queue if not there

// check name uniqueness: we have a root to start with directly

// special check for root resources: must not be set

// Check the partition configuration. Any parsing issues will return an error which means that the
// configuration is invalid. This *must* be called before the configuration is activated. Any
// configuration that does not pass must be rejected.
// Check performed:
// - at least 1 partition must be defined
// - no more than 1 partition called "default"
// For the sub components:
// - The queue config is syntax checked
// - The placement rules are syntax checked
// - The user objects are syntax checked
func Validate(newConfig *SchedulerConfig) error { _ = "STUB: not implemented"; return nil }

// check uniqueness

// check the queue structure

// write back the partition to keep changes

// returns the longest fixed queue path defined by the placement rule chain
// e.g. the chain is fixed->tag->user, returns something like "root.users.<tag>.<user>",
// the longest static part is "root.users"
func getLongestPlacementPaths(rules []PlacementRule) ([]placementStaticPath, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func getLongestStaticPath(rule PlacementRule) (staticPath, ruleChain string, foundDynamicRule bool, err error) {
	_ = "STUB: not implemented"
	return "", "", false, nil
}

// error, only the first fixed rule can be fully qualified

func getRuleChain(r PlacementRule) []PlacementRule { _ = "STUB: not implemented"; return nil }
