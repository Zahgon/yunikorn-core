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

package security

import (
	"os/user"
	"sync"
	"sync/atomic"
	"time"

	"github.com/apache/yunikorn-core/pkg/common/configs"
	"github.com/apache/yunikorn-core/pkg/locking"
	"github.com/apache/yunikorn-scheduler-interface/lib/go/si"
)

const (
	negcache        = 30  // time to cache failures for lookups in seconds
	poscache        = 300 // time to cache a positive lookup in seconds
	cleanerInterval = 60  // default cleaner interval
)

// global variables
var instance *UserGroupCache // The instance of the cache
var once = &sync.Once{}      // Make sure we can only create the cache once
var stopped atomic.Bool      // whether UserGroupCache is stopped (needed for multiple partitions)

// Cache for the user entries.
type UserGroupCache struct {
	lock     locking.RWMutex
	interval time.Duration
	ugs      map[string]*UserGroup
	// methods that allow mocking of the class or extending to use non OS solutions
	lookup        func(userName string) (*user.User, error)
	lookupGroupID func(gid string) (*user.Group, error)
	groupIds      func(osUser *user.User) ([]string, error)
	stop          chan struct{}
}

// The structure of the entry in the cache.
type UserGroup struct {
	User     string
	Groups   []string
	failed   bool
	resolved int64
}

const (
	Default = ""
	Ldap    = "ldap"
	Test    = "test"
	Os      = "os"
)

// Get the resolver for the user and group info.
// Current setup allows three resolvers:
// * NO resolver: default, no user or group resolution just return the info (k8s use case)
// * OS resolver: uses the OS libraries to resolve user and group memberships
// * Test resolver: fake resolution for testing
// * Ldap resolver: uses the LDAP protocol to resolve user and group memberships
func GetUserGroupCache(ugr configs.UserGroupResolver, ldapConfigReader ConfigReader, ldapAccess LdapAccess) *UserGroupCache {
	_ = "STUB: not implemented"
	return nil
}

// Run the cleanup in a separate routine
func (c *UserGroupCache) run() { _ = "STUB: not implemented"; return }

// Do the real work for the cache cleanup
func (c *UserGroupCache) cleanUpCache() { _ = "STUB: not implemented"; return }

// clean up the cache so we do not grow out of bounds

// walk over the entries in the map and delete the expired ones, cleanup based on the resolved time.
// Negative cached entries will expire quicker

// reset the cached content, test use only
func (c *UserGroupCache) resetCache() { _ = "STUB: not implemented"; return }

func (c *UserGroupCache) ConvertUGI(ugi *si.UserGroupInformation, force bool) (UserGroup, error) {
	_ = "STUB: not implemented"
	// check if we have a user to convert
	return *new(UserGroup), nil
}

// app creation is forced, so we need to synthesize a user / group

// try to resolve the user if group info is empty otherwise we just convert

// If groups are already present we should just convert

// Get the user group information. An error will still return a UserGroup.
// The Failed flag in the object will be set to true for any failures.
// The information is cached, negatively and positively.
func (c *UserGroupCache) GetUserGroup(userName string) (UserGroup, error) {
	_ = "STUB: not implemented"
	// check if we have a user to resolve
	return *new(UserGroup), nil
}

// look in the cache before resolving

// return if valid positive cache hit (not failed and not expired)

// create a fresh entry for re-resolution unless we have a fresh negative cache hit

// if we failed before we could get an object back, return the existing one with an error

// resolve if we do not have it in the cache
// find the user first, then resolve the groups

// skip group resolution if we did not find the user

// groups are updated in the object directly

// log a failure and continue

// all resolved (or not) but use this time stamp

// add it to the cache, even if we fail negative cache is also good to know

func (c *UserGroupCache) Stop() {
	_ = "STUB: not implemented"
	// make sure that in case of multiple partitions, we call Stop() only once (the instance is shared)
	// see ClusterContext.Stop()
	return
}

// Clear the cache before resetting the instance

// re-init so that GetUserGroupCache() can create a new instance again

// Resolve the groups for the user if the user exists
func (ug *UserGroup) resolveGroups(osUser *user.User, c *UserGroupCache) error {
	_ = "STUB: not implemented"
	// resolve the primary group and add it first
	return nil
}

// resolve the group IDs for the user

// we have a list hide the failure to resolve some of the groups and just add them as IDs

// skip the primary group if it is in the list
