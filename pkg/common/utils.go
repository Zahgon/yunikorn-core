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

package common

import (
	"errors"
	"time"

	"github.com/apache/yunikorn-scheduler-interface/lib/go/si"
)

var (
	// ErrorTimeout returned if waiting for a condition times out
	ErrorTimeout = errors.New("timeout waiting for condition")
)

func GetNormalizedPartitionName(partitionName string, rmID string) string {
	_ = "STUB: not implemented"
	return ""
}

// handle already normalized partition name

func GetRMIdFromPartitionName(partitionName string) string { _ = "STUB: not implemented"; return "" }

func GetPartitionNameWithoutClusterID(partitionName string) string {
	_ = "STUB: not implemented"
	return ""
}

// Generate a new uuid. The chance that we generate a collision is really small.
// As long as we check the UUID before we communicate it back to the RM we can still replace it without a problem.
func GetNewUUID() string { _ = "STUB: not implemented"; return "" }

func GetBoolEnvVar(key string, defaultVal bool) bool { _ = "STUB: not implemented"; return false }

// ConvertSITimeout Convert a SI execution timeout, given in milliseconds into a time.Duration object.
// This will always return a positive value or zero (0).
// A negative timeout will be converted into zero (0), which means never timeout.
// The conversion handles overflows in the conversion by setting it to zero (0) also.
func ConvertSITimeout(millis int64) time.Duration {
	_ = "STUB: not implemented"
	// handle negative and 0 value (no timeout)
	return *new(time.Duration)
}

// just handle max wrapping, no need to handle min wrapping

// ConvertSITimeoutWithAdjustment Similar to ConvertSITimeout, but this function also adjusts the timeout if
// "creationTime" is defined. It's used during Yunikorn restart, in order to properly track how long a placeholder pod should
// be in "Running" state.
func ConvertSITimeoutWithAdjustment(siApp *si.AddApplicationRequest, defaultTimeout time.Duration) time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

func adjustTimeout(timeout time.Duration, siApp *si.AddApplicationRequest) time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

// smallest allowed timeout value

func ConvertSITimestamp(ts string) time.Time { _ = "STUB: not implemented"; return *new(time.Time) }

func GetRequiredNodeFromTag(tags map[string]string) string { _ = "STUB: not implemented"; return "" }

func IsAllowPreemptSelf(policy *si.PreemptionPolicy) bool { _ = "STUB: not implemented"; return false }

func IsAllowPreemptOther(policy *si.PreemptionPolicy) bool { _ = "STUB: not implemented"; return false }

// IsAppCreationForced returns true if the application creation is triggered by the shim
// reporting an existing allocation. In this case, it needs to be accepted regardless
// of whether it maps to a valid queue.
func IsAppCreationForced(tags map[string]string) bool { _ = "STUB: not implemented"; return false }

// IsRecoveryQueue returns true if the given queue represents the recovery queue
func IsRecoveryQueue(queueName string) bool { _ = "STUB: not implemented"; return false }

// ZeroTimeInUnixNano return the unix nano or nil if the time is zero.
func ZeroTimeInUnixNano(t time.Time) *int64 { _ = "STUB: not implemented"; return nil }

func WaitForCondition(interval time.Duration, timeout time.Duration, eval func() bool) error {
	_ = "STUB: not implemented"
	return nil
}

func GetConfigurationBool(configs map[string]string, key string, defaultValue bool) bool {
	_ = "STUB: not implemented"
	return false
}

func GetConfigurationUint(configs map[string]string, key string, defaultValue uint64) uint64 {
	_ = "STUB: not implemented"
	return 0
}

func GetConfigurationInt(configs map[string]string, key string, defaultValue int) int {
	_ = "STUB: not implemented"
	return 0
}
