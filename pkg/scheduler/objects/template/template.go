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

package template

import (
	"github.com/apache/yunikorn-core/pkg/common/configs"
	"github.com/apache/yunikorn-core/pkg/common/resources"
	"github.com/apache/yunikorn-core/pkg/webservice/dao"
)

type Template struct {
	maxApplications    uint64
	properties         map[string]string
	maxResource        *resources.Resource
	guaranteedResource *resources.Resource
}

// FromConf converts the configs.ChildTemplate to a Template.
// It returns error if it fails to parse configs.
// It returns nil value if the configs.ChildTemplate is empty
func FromConf(template *configs.ChildTemplate) (*Template, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func isChildTemplateEmpty(template *configs.ChildTemplate) bool {
	_ = "STUB: not implemented"
	return false
}

// A non-empty list of empty property values is also empty
func isMapEmpty(m map[string]string) bool { _ = "STUB: not implemented"; return false }

func newTemplate(maxApplications uint64, properties map[string]string, maxResource *resources.Resource, guaranteedResource *resources.Resource) *Template {
	_ = "STUB: not implemented"
	return nil
}

// GetMaxApplications returns max applications.
func (t *Template) GetMaxApplications() uint64 { _ = "STUB: not implemented"; return 0 }

// GetProperties returns a copy of properties. An empty map replaces the null value
func (t *Template) GetProperties() map[string]string { _ = "STUB: not implemented"; return nil }

// GetMaxResource returns a copy of max resource. it can be null
func (t *Template) GetMaxResource() *resources.Resource { _ = "STUB: not implemented"; return nil }

// GetGuaranteedResource returns a copy of guaranteed resource. it can be null
func (t *Template) GetGuaranteedResource() *resources.Resource {
	_ = "STUB: not implemented"
	return nil
}

// GetTemplateInfo converts this to a TemplateInfo
func (t *Template) GetTemplateInfo() *dao.TemplateInfo { _ = "STUB: not implemented"; return nil }
