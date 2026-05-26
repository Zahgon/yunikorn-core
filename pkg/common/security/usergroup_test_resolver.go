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
)

const (
	Testuser  = "testuser"
	Testuser1 = "testuser1"
	Testuser2 = "testuser2"
	Testuser3 = "testuser3"
	Testuser4 = "testuser4"
	Testuser5 = "testuser5"
)

// Get the cache with a test resolver
// cleaner runs every second
func GetUserGroupCacheTest() *UserGroupCache { _ = "STUB: not implemented"; return nil }

// test function only
func lookup(userName string) (*user.User, error) {
	_ = "STUB: not implemented"
	// 1st test user: all OK
	return nil, nil
}

// 2nd test user: primary group does not resolve

// all other users fail

// test function only
func lookupGroupID(gid string) (*user.Group, error) { _ = "STUB: not implemented"; return nil, nil }

// fail all groups under 1000

// fixed return: group + id as the name

// test function only
func groupIds(osUser *user.User) ([]string, error) { _ = "STUB: not implemented"; return nil, nil }

// group list might return primary group ID also
