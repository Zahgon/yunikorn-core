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
	"regexp"
)

// User and group regexp, must allow at least what we allow in the config checks
// See configs.UserNameRegExp and configs.GroupRegExp in the config validator.
var userNameRegExp = regexp.MustCompile("^[_a-zA-Z][a-zA-Z0-9_.@-]*[$]?$")
var groupRegExp = regexp.MustCompile("^[_a-zA-Z][a-zA-Z0-9_-]*$")

type ACL struct {
	users      map[string]bool
	groups     map[string]bool
	allAllowed bool
}

// the ACL allows all access, set the flag
func (a *ACL) setAllAllowed(part string) { _ = "STUB: not implemented"; return }

// set the user list in the ACL, invalid user names are ignored.
// If the silence flag is set to true, the function will not log when setting the users.
func (a *ACL) setUsers(userList []string, silence bool) { _ = "STUB: not implemented"; return }

// special case if the user list is just the wildcard

// add all users to the map

// skip an empty user (happens if ACL is just groups)

// check the users validity

// set the group list in the ACL, invalid group names are ignored
// If the silence flag is set to true, the function will not log when setting the groups.
func (a *ACL) setGroups(groupList []string, silence bool) { _ = "STUB: not implemented"; return }

// special case if the wildcard was already set

// add all groups to the map

// skip an empty group (happens if ACL is just users and ends in space)

// check the group validity

// create a new ACL from scratch
func NewACL(aclStr string, silence bool) (ACL, error) {
	_ = "STUB: not implemented"
	return *new(ACL), nil
}

// before trimming check
// should have no more than two groups defined

// trim and check for wildcard

// parse users and groups

// Check if the user has access
func (a ACL) CheckAccess(userObj UserGroup) bool {
	_ = "STUB: not implemented"
	// shortcut allow all
	return false
}

// if the ACL is not the wildcard we have non nil lists
// check user access

// get groups for the user and check them
