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

package ugm

import (
	"sync"

	"github.com/apache/yunikorn-core/pkg/common/configs"
	"github.com/apache/yunikorn-core/pkg/common/resources"
	"github.com/apache/yunikorn-core/pkg/common/security"
	"github.com/apache/yunikorn-core/pkg/locking"
)

var once sync.Once
var m *Manager

// Manager implements tracker. A User Group Manager to track the usage for both user and groups.
// Holds object of both user and group trackers
type Manager struct {
	userTrackers              map[string]*UserTracker
	groupTrackers             map[string]*GroupTracker
	userWildCardLimitsConfig  map[string]*LimitConfig            // Hold limits settings of user '*'
	groupWildCardLimitsConfig map[string]*LimitConfig            // Hold limits settings of group '*'
	configuredGroups          map[string][]string                // Hold groups for all configured queue paths.
	userLimits                map[string]map[string]*LimitConfig // Holds queue path * user limit config
	groupLimits               map[string]map[string]*LimitConfig // Holds queue path * group limit config
	events                    *ugmEvents
	locking.RWMutex
}

func newManager() *Manager { _ = "STUB: not implemented"; return nil }

func GetUserManager() *Manager { _ = "STUB: not implemented"; return nil }

// LimitConfig Holds limit settings of wild card user/group
type LimitConfig struct {
	maxResources    *resources.Resource
	maxApplications uint64
}

// IncreaseTrackedResource Increase the resource usage for the given user group and queue path combination.
// As and when every allocation or asks requests fulfilled on application, corresponding user and group
// resource usage would be increased against specific application.
func (m *Manager) IncreaseTrackedResource(queuePath, applicationID string, usage *resources.Resource, user security.UserGroup) {
	_ = "STUB: not implemented"
	return
}

// since we check headroom before an increase this should never result in a creation...
// some tests might not go through a scheduling that cycle so leave this

// make sure the user has a groupTracker for this application, if not yet there add it
// since we check headroom before an increase this should never result in a call...
// some tests might not go through a scheduling cycle so leave this

// DecreaseTrackedResource Decrease the resource usage for the given user group and queue path combination.
// As and when every allocation or asks release happens, corresponding user and group
// resource usage would be decreased against specific application. When the final asks release happens, removeApp should be set to true and
// application itself would be removed from the tracker and no more usage would be tracked further for that specific application.
func (m *Manager) DecreaseTrackedResource(queuePath, applicationID string, usage *resources.Resource, user security.UserGroup, removeApp bool) {
	_ = "STUB: not implemented"
	return
}

// get the group now as the decrease might remove the app from the user if removeApp is true

// if the app did not have a group we're done otherwise update the groupTracker

func (m *Manager) GetUserTrackers() []*UserTracker { _ = "STUB: not implemented"; return nil }

// GetUserTracker returns the UserTracker object if defined for the user and a nil otherwise.
func (m *Manager) GetUserTracker(user string) *UserTracker { _ = "STUB: not implemented"; return nil }

func (m *Manager) GetGroupTrackers() []*GroupTracker { _ = "STUB: not implemented"; return nil }

// GetGroupTracker returns the GroupTracker object if defined for the group and a nil otherwise.
func (m *Manager) GetGroupTracker(group string) *GroupTracker {
	_ = "STUB: not implemented"
	return nil
}

// ensureGroupTrackerForApp creates a group tracker to user and application link.
// The userTracker MUST have been created and the application SHOULD not be tracked yet for the user.
func (m *Manager) ensureGroupTrackerForApp(queuePath, applicationID string, user security.UserGroup) {
	_ = "STUB: not implemented"
	return
}

// sanity check: caller should not have called this function if the application is already tracked

// check which group this matches

// something matched, get the tracker or create if it does not exist

// set this even if groupTracker is nil, as that was the final result of the resolution
// a nil group tracker means we do not track

// ensureGroup returns the group to be used for tracking based on the user and queuePath
// A user can belong to zero or more groups.
// Limits are configured for different groups at different queue hierarchy.
// Among these multiple groups stored in security.UserGroup, matching against group for which limit has been configured happens from leaf to root and first
// matching group would be picked and used as user's group
func (m *Manager) ensureGroup(user security.UserGroup, queuePath string) string {
	_ = "STUB: not implemented"
	// no groups nothing to do here
	return ""
}

// ensureGroupInternal checks the config for a matching group to track against.
// Matching starts at the leaf queue and works upwards towards the root.
// If nothing matches an empty string is returned.
func (m *Manager) ensureGroupInternal(userGroups []string, queuePath string) string {
	_ = "STUB: not implemented"
	return ""
}

// nothing matched check if we have the wildcard

// no match at this level check one level higher if it is there, otherwise no match

func (m *Manager) UpdateConfig(config configs.QueueConfig, queuePath string) error {
	_ = "STUB: not implemented"
	return nil
}

// Holds queue path * user limit config
// Holds queue path * group limit config

// as and when parse new configs, store them in temporary maps

// compare existing config with new configs stored in above temporary maps

// compare existing wild card user config with new configs stored in above temporary maps

// apply wild card user limits to all existing users for which no limits configured explicitly

// switch over - replace the existing config with new configs

func (m *Manager) internalProcessConfig(cur configs.QueueConfig, queuePath string, newUserLimits map[string]map[string]*LimitConfig, newGroupLimits map[string]map[string]*LimitConfig,
	newUserWildCardLimitsConfig map[string]*LimitConfig, newGroupWildCardLimitsConfig map[string]*LimitConfig, newConfiguredGroups map[string][]string) error {
	_ = "STUB: not implemented"
	// Traverse limits of specific queue path
	return nil
}

// clearEarlierSetLimits Clear already configured limits of users and groups for which limits have been configured before but not now
func (m *Manager) clearEarlierSetLimits(newUserLimits map[string]map[string]*LimitConfig, newGroupLimits map[string]map[string]*LimitConfig) {
	_ = "STUB: not implemented"
	return
}

// Clear already configured limits of group for which limits have been configured before but not now

// Clear already configured limits of user for which limits have been configured before but not now

// clearEarlierSetUserWildCardLimits Traverse new wild card user config and decide whether earlier usage needs to be cleared/updated or not
// by comparing with the existing config. If config set earlier but not now, then traverse all users, check whether wild card limit has been applied/used or not.
// Reset earlier settings for the users only when wild card user limit has been applied.
// If config set earlier and now as well, then traverse all users and apply the current wild card user limit configs
// only when wild card user limit has been applied earlier.
func (m *Manager) clearEarlierSetUserWildCardLimits(newUserWildCardLimits map[string]*LimitConfig, newUserLimits map[string]map[string]*LimitConfig) {
	_ = "STUB: not implemented"
	return
}

// Does queue path exist? In case wild limit does not exist, reset limit settings and useWildCard flag for all those users

// In case wild card user limit exists, compare the old wild card limits with new limits for existing users already using wild card limits.
// In case of difference, set new limits for all those users.

// applyWildCardUserLimits Traverse new wild card user config and apply the limits for all existing users for which no limits configured explicitly
func (m *Manager) applyWildCardUserLimits(newUserWildCardLimits map[string]*LimitConfig, newUserLimits map[string]map[string]*LimitConfig) {
	_ = "STUB: not implemented"
	return
}

// clearEarlierSetUserLimits Traverse new user config and decide whether earlier usage needs to be cleared or not
// by comparing with the existing config. Reset earlier usage only config set earlier but not now
func (m *Manager) clearEarlierSetUserLimits(newUserLimits map[string]map[string]*LimitConfig) {
	_ = "STUB: not implemented"
	return
}

// Is queue path exists?

// Queue path exists. Is user exists?

// resetUserEarlierUsage Clear or reset earlier usage only when user already tracked for the queue path.
// Reset the max apps and max resources to default, unlink the end leaf queue of queue path from its immediate parent and
// eventually remove user tracker object itself from ugm if it can be removed.
func (m *Manager) resetUserEarlierUsage(ut *UserTracker, queuePath string) {
	_ = "STUB: not implemented"
	// Is this user already tracked for the queue path?
	return
}

// Is there any running applications in end queue of this queue path? If not, then remove the linkage between end queue and its immediate parent

// clearEarlierSetGroupLimits Traverse new group config and decide whether earlier usage needs to be cleared or not
// by comparing with the existing config. Reset earlier usage only config set earlier but not now
func (m *Manager) clearEarlierSetGroupLimits(newGroupLimits map[string]map[string]*LimitConfig) {
	_ = "STUB: not implemented"
	return
}

// Is queue path exists?

// Queue path exists. Is group exists?

// resetGroupEarlierUsage Clear or reset earlier usage only when group already tracked for the queue path.
// Decrease the group usage and collect the list of applications for which user app group linkage needs to be broken.
// Reset the max apps and max resources to default, unlink the end leaf queue of queue path from its immediate parent and
// eventually remove group tracker object itself from ugm if it can be removed.
func (m *Manager) resetGroupEarlierUsage(gt *GroupTracker, queuePath string) {
	_ = "STUB: not implemented"
	return
}

// Is there any running applications in end queue of this queue path? If not, then remove the linkage between end queue and its immediate parent

func (m *Manager) replaceLimitConfigs(newUserLimits map[string]map[string]*LimitConfig, newGroupLimits map[string]map[string]*LimitConfig,
	newUserWildCardLimitsConfig map[string]*LimitConfig, newGroupWildCardLimitsConfig map[string]*LimitConfig, newConfiguredGroups map[string][]string) {
	_ = "STUB: not implemented"
	return
}

func (m *Manager) setUserLimits(user string, limitConfig *LimitConfig, queuePath string) error {
	_ = "STUB: not implemented"
	return nil
}

func (m *Manager) setGroupLimits(group string, limitConfig *LimitConfig, queuePath string) error {
	_ = "STUB: not implemented"
	return nil
}

// getUserTracker returns the requested user tracker and creates one if it does not exist.
// This only happens if the user does not have any limits in the config.
// Wildcard limits should be applied for this user as part of the checks.
func (m *Manager) getUserTracker(user string) *UserTracker { _ = "STUB: not implemented"; return nil }

func (m *Manager) getUserWildCardLimitsConfig(queuePath string) *LimitConfig {
	_ = "STUB: not implemented"
	return nil
}

// Headroom calculates the headroom for this specific application that runs as the user and group.
func (m *Manager) Headroom(queuePath, applicationID string, user security.UserGroup) *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

// make sure the user has a groupTracker for this application, if not yet there add it

// check if this application now has group tracking, if not we're done

// CanRunApp checks the maxApplications for this specific application that runs as the user and group.
func (m *Manager) CanRunApp(queuePath, applicationID string, user security.UserGroup) bool {
	_ = "STUB: not implemented"
	return false
}

// make sure the user has a groupTracker for this application, if not yet there add it

// check if this application now has group tracking, if not we're done

// ClearUserTrackers only for tests
func (m *Manager) ClearUserTrackers() { _ = "STUB: not implemented"; return }

// ClearGroupTrackers only for tests
func (m *Manager) ClearGroupTrackers() { _ = "STUB: not implemented"; return }

// ClearConfigLimits only for tests
func (m *Manager) ClearConfigLimits() { _ = "STUB: not implemented"; return }

// GetUserResources returns the root queue maxResources for the user
// Should only be used in tests
func (m *Manager) GetUserResources(user string) *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

// GetGroupResources returns the root queue maxResources
// Should only be used in tests
func (m *Manager) GetGroupResources(group string) *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}
