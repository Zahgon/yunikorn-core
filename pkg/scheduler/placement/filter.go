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
	"regexp"

	"github.com/apache/yunikorn-core/pkg/common/configs"
	"github.com/apache/yunikorn-core/pkg/common/security"
	"github.com/apache/yunikorn-core/pkg/webservice/dao"
)

const (
	filterAllow = "allow"
	filterDeny  = "deny"
)

type Filter struct {
	allow     bool
	empty     bool
	userList  map[string]bool
	groupList map[string]bool
	userExp   *regexp.Regexp
	groupExp  *regexp.Regexp
}

// Check if the user is allowed by the filter
// First check the user list and then the group list
// List matching is case sensitive, expression matching might not be (depends on regexp)
func (filter Filter) allowUser(userObj security.UserGroup) bool {
	_ = "STUB: not implemented"
	return false
}

// if nothing is filtered just return the type

// if we have found the user in the list stop looking and return

// not in the user list, check the groups in the list
// walk over the list first match is taken

// Filter the user based on username: return true if the user is in the list or regexp and false if not
func (filter Filter) filterUser(user string) bool {
	_ = "STUB: not implemented"
	// if regexp is set run regexp
	return false
}

// check the members

// Filter the user based on group getName: return true if the group is in the list or regexp and false if not
func (filter Filter) filterGroup(group string) bool {
	_ = "STUB: not implemented"
	// if regexp is set run regexp
	return false
}

// check the members

// filterDAO returns the DAO object for the filter.
// Returns nil if the filter is considered "empty"
func (filter Filter) filterDAO() *dao.FilterDAO {
	_ = "STUB: not implemented"
	// do not render an empty filter in the DAO
	return nil
}

// Create a new filter based on the checked config
// There should be no errors as the config is syntax checked before we get to this point.
func newFilter(conf configs.Filter) Filter { _ = "STUB: not implemented"; return *new(Filter) }

// type can only be '' , allow or deny.

// create the user list or regexp

// check for regexp characters that cannot be in a user

// regexp not found consider this a user, sanity check the entry
// single entry just a user

// if there are 2 or more users create a list

// sanity check the entry, do not add if it does not comply

// check what we have created

// create the group list or regexp

// check for regexp characters that cannot be in a group

// regexp not found consider this a group, sanity check the entry
// single entry just a group

// if there are 2 or more groups create a list

// sanity check the entry, do not add if it does not comply

// check what we have created

// log the filter with all details (only at debug)

func logFilter(filter *Filter) { _ = "STUB: not implemented"; return }
