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

package resources

import (
	"github.com/apache/yunikorn-scheduler-interface/lib/go/si"
)

type Resource struct {
	Resources map[string]Quantity
}

// No unit defined here for better performance
type Quantity int64

func (q Quantity) string() string { _ = "STUB: not implemented"; return "" }

// Never update value of Zero
var Zero = NewResource()

func NewResource() *Resource { _ = "STUB: not implemented"; return nil }

func NewResourceFromProto(proto *si.Resource) *Resource { _ = "STUB: not implemented"; return nil }

func NewResourceFromMap(m map[string]Quantity) *Resource { _ = "STUB: not implemented"; return nil }

// Create a new resource from a string.
// The string must be a json marshalled si.Resource.
func NewResourceFromString(str string) (*Resource, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Create a new resource from the config map.
// The config map must have been checked before being applied. The check here is just for safety so we do not crash.
func NewResourceFromConf(configMap map[string]string) (*Resource, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (r *Resource) String() string { _ = "STUB: not implemented"; return "" }

func (r *Resource) DAOMap() map[string]int64 { _ = "STUB: not implemented"; return nil }

// Convert to a protobuf implementation
// a nil resource passes back an empty proto object
func (r *Resource) ToProto() *si.Resource { _ = "STUB: not implemented"; return nil }

// Clone returns a clone (copy) of the resource it is called on.
// This provides a deep copy of the object with the exact same member set.
// NOTE: this is a clone not a sparse copy of the original.
func (r *Resource) Clone() *Resource { _ = "STUB: not implemented"; return nil }

// Prune removes any resource type that has a zero value set.
// Note that a zero value set and a type not being set are interpreted differently for quotas.
func (r *Resource) Prune() { _ = "STUB: not implemented"; return }

// AddTo adds the resource to the base updating the base resource
// Should be used by temporary computation only
// A nil base resource does not change
// A nil passed in resource is treated as a zero valued resource and leaves base unchanged
func (r *Resource) AddTo(add *Resource) { _ = "STUB: not implemented"; return }

// Subtract from the resource the passed in resource by updating the resource it is called on.
// Should be used by temporary computation only
// A nil base resource does not change
// A nil passed in resource is treated as a zero valued resource and leaves the base unchanged.
func (r *Resource) SubFrom(sub *Resource) { _ = "STUB: not implemented"; return }

// Multiply the resource by the ratio updating the resource it is called on.
// Should be used by temporary computation only.
func (r *Resource) MultiplyTo(ratio float64) { _ = "STUB: not implemented"; return }

// Calculate how well the receiver fits in "fit"
//   - A score of 0 is a fit (similar to FitIn)
//   - The score is calculated only using resource type defined in the fit resource.
//   - The score has a range between 0..#fit-res (the number of resource types in fit)
//   - Same score means same fit
//   - The lower the score the better the fit (0 is a fit)
//   - Each individual score is calculated as follows: score = (fitVal - resVal) / fitVal
//     That calculation per type is summed up for all resource types in fit.
//     example 1: fit memory 1000; resource 100; score = 0.9
//     example 2: fit memory 150; resource 15; score = 0.9
//     example 3: fit memory 100, cpu 1; resource memory 10; score = 1.9
//   - A nil receiver gives back the maximum score (number of resources types in fit)
func (r *Resource) FitInScore(fit *Resource) float64 {
	_ = "STUB: not implemented"

	// short cut for a nil receiver and fit
	return 0
}

// walk over the defined values

// negative is treated as 0 and fits always

// negative is treated as 0 and gives max score of 1

// smaller values fit: score = 0 for those

// Wrapping safe calculators for the quantities of resources.
// They will always return a valid int64. Logging if the calculator wrapped the value.
// Returning the appropriate MaxInt64 or MinInt64 value.
func addVal(valA, valB Quantity) Quantity {
	_ = "STUB: not implemented"
	return *

	// check if the sign wrapped
	new(Quantity)
}

// return the minimum possible

// return the maximum possible

// not wrapped normal case

func subVal(valA, valB Quantity) Quantity { _ = "STUB: not implemented"; return *new(Quantity) }

func mulVal(valA, valB Quantity) Quantity {
	_ = "STUB: not implemented"
	// optimise the zero cases (often hit with zero resource)
	return *new(Quantity)
}

// check the wrapping
// MinInt64 * -1 is special: it returns MinInt64, it should return MaxInt64 but does not trigger
// wrapping if not specially checked

// return the minimum possible

// return the maximum possible

// not wrapped normal case

func mulValRatio(value Quantity, ratio float64) Quantity {
	_ = "STUB: not implemented"
	// optimise the zero cases (often hit with zero resource)
	return *new(Quantity)
}

// protect against positive integer overflow

// protect against negative integer overflow

// not wrapped normal case

// Operations on resources: the operations leave the passed in resources unchanged.
// Resources are sparse objects in all cases an undefined quantity is assumed zero (0).
// All operations must be nil safe.
// All operations that take more than one resource return a union of resource entries
// defined in both resources passed in. Operations must be able to handle the sparseness
// of the resource objects

// Add resources returning a new resource with the result
// A nil resource is considered an empty resource
func Add(left, right *Resource) *Resource {
	_ = "STUB: not implemented"
	// check nil inputs and shortcut
	return nil
}

// neither are nil, clone one and add the other

// Subtract resource returning a new resource with the result
// A nil resource is considered an empty resource
// This might return negative values for specific quantities
func Sub(left, right *Resource) *Resource {
	_ = "STUB: not implemented"
	// check nil inputs and shortcut
	return nil
}

// neither are nil, clone one and sub the other

// SubOnlyExisting subtracts delta from base resource, ignoring any type not defined in the base resource.
func SubOnlyExisting(base, delta *Resource) *Resource {
	_ = "STUB: not implemented"
	// check nil inputs and shortcut
	return nil
}

// neither are nil, subtract the delta

// AddOnlyExisting adds delta to base resource, ignoring any type not defined in the base resource.
func AddOnlyExisting(base, delta *Resource) *Resource {
	_ = "STUB: not implemented"
	// check nil inputs and shortcut
	return nil
}

// neither are nil, add the delta

// SubEliminateNegative subtracts resource returning a new resource with the result
// A nil resource is considered an empty resource
// This will return 0 values for negative values
func SubEliminateNegative(left, right *Resource) *Resource { _ = "STUB: not implemented"; return nil }

// SubErrorNegative subtracts resource returning a new resource with the result. A nil resource is considered
// an empty resource. This will return an error if any value in the result is negative.
// The caller should at least log the error.
// The returned resource is valid and has all negative values reset to 0
func SubErrorNegative(left, right *Resource) (*Resource, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Internal subtract resource returning a new resource with the result and an error message when a
// quantity in the result was less than zero. All negative values are reset to 0.
func subNonNegative(left, right *Resource) (*Resource, string) {
	_ = "STUB: not implemented"

	// check nil inputs and shortcut
	return nil, ""
}

// neither are nil, clone one and sub the other

// make sure value is not negative

// FitIn checks if smaller fits in the defined resource
// Types not defined in resource this is called against are considered 0 for Quantity
// A nil resource is treated as an empty resource (no types defined)
func (r *Resource) FitIn(smaller *Resource) bool { _ = "STUB: not implemented"; return false }

// FitInMaxUndef checks if smaller fits in the defined resource
// Types not defined in resource this is called against are considered the maximum value for Quantity
// A nil resource is treated as an empty resource (no types defined)
func (r *Resource) FitInMaxUndef(smaller *Resource) bool { _ = "STUB: not implemented"; return false }

// FitInActual checks if smaller fits in the defined resource based on the actual values. Negative values too are compared as is.
// Types not defined in resource this is called against are skipped
// A nil resource is treated as an empty resource (no types defined)
func (r *Resource) FitInActual(smaller *Resource) bool { _ = "STUB: not implemented"; return false }

// Check if smaller fits in the defined resource
// Negative values will be treated as 0 if actual flag is false. Otherwise, use the value as is and do the comparison later
// A nil resource is treated as an empty resource, behaviour defined by skipUndef
func (r *Resource) fitIn(smaller *Resource, skipUndef bool, actual bool) bool {
	_ = "STUB: not implemented"
	return false

	// shadows in the local function not seen by the callers.
}

// shortcut: a nil resource always fits because negative values are treated as 0
// this step explicitly does not check for zero values or an empty resource that is handled by the loop

// skip if not defined (queue quota checks: undefined resources are considered max)

// getShareFairForDenominator attempts to computes the denominator for a queue's fair share ratio.
// Here Resources can be either guaranteed Resources or fairmax Resources.
// If the quanity is explicitly 0 or negative, we will check usage.  If usage >= 0, the share will be set to 1.0.  Otherwise, it will be set 0.0.
func getShareFairForDenominator(resourceType string, allocated Quantity, denominatorResources *Resource) (float64, bool) {
	_ = "STUB: not implemented"
	return 0, false
}

// explicit 0 or negative value with NO usage

// explicit 0 or negative value with usage

// no denominator. ie. no guarantee or fairmax for resourceType

// getFairShare produces a ratio which represents it's current 'fair' share usage.
// Iterate over all of the allocated resource types.  For each, compute the ratio, ultimately returning the max ratio encountered.
// The numerator will be the allocated usage.
// If guarantees are present, they will be used for the denominator, otherwise we will fallback to the 'maxfair' capacity of the cluster.
func getFairShare(allocated, guaranteed, fair *Resource) float64 {
	_ = "STUB: not implemented"
	return 0
}

// if usage <= 0, resource has no share

// GetShares Get the share of each resource quantity when compared to the total
// resource quantity. Resource type agnostic. Sort shares to order the same based on dominant resource.
// NOTE: shares can be negative and positive in the current assumptions
func GetShares(res, total *Resource) []float64 { _ = "STUB: not implemented"; return nil }

// GetSharesTypeWise Get the share of each resource quantity when compared to the total
// resources quantity
// NOTE: shares can be negative and positive in the current assumptions
func GetSharesTypeWise(res, total *Resource) map[string]float64 {
	_ = "STUB: not implemented"
	return nil
}

func internalGetShares(res, total *Resource) ([]float64, map[string]float64) {
	_ = "STUB: not implemented"
	// shortcut if the passed in resource to get the share on is nil or empty (sparse)
	return nil, nil
}

// no usage then there is no share (skip prevents NaN)
// floats init to 0 in the array anyway

// Share is usage if total is nil or zero for this resource
// Resources are integer so we could divide by 0. Handle it specifically here,
// similar to a nil total resource. The check is not to prevent the divide by 0 error.
// Compare against zero total resource fails without the check and some sorters use that.

// negative share is logged

// negative share is logged

// sort in increasing order, NaN can not be part of the list

// Calculate share for left of total and right of total.
// This returns the same value as compareShares does:
// 0 for equal shares
// 1 if the left share is larger
// -1 if the right share is larger
func CompUsageRatio(left, right, total *Resource) int { _ = "STUB: not implemented"; return 0 }

// Calculate share for left of total and right of total separately.
// This returns the same value as compareShares does:
// 0 for equal shares
// 1 if the left share is larger
// -1 if the right share is larger
func CompUsageRatioSeparately(leftAllocated, leftGuaranteed, leftFairMax, rightAllocated, rightGuaranteed, rightFairMax *Resource) int {
	_ = "STUB: not implemented"
	return 0
}

// Get fairness ratio calculated by:
// highest share for left resource from total divided by
// highest share for right resource from total.
// If highest share for the right resource is 0 fairness is 1
func FairnessRatio(left, right, total *Resource) float64 { _ = "STUB: not implemented"; return 0 }

// Get the largest value from the shares

// calculate the ratio

// divide by zero gives special NaN back change it to 1

// Compare the shares and return the compared value
// 0 for equal shares
// 1 if the left share is larger
// -1 if the right share is larger
func compareShares(lshares, rshares []float64) int {
	_ = "STUB: not implemented"
	// get the length of the shares: a nil or empty share list gives -1
	return 0
}

// if both lists have at least 1 share start comparing

// we got to the end: one of the two indexes must be negative or both are
// case 1: nothing left on either side all shares are equal

// case 2: values left for the left shares

// case 3: values left for the right shares

// all left over values were 0 still equal (sparse resources)

// Equals Compare the resources based on common resource type available in both left and right Resource
// Resource type available in left Resource but not in right Resource and vice versa is not taken into account
// False in case anyone of the resources is nil
// False in case resource type value differs
// True in case when resource type values of left Resource matches with right Resource if resource type is available
func Equals(left, right *Resource) bool { _ = "STUB: not implemented"; return false }

// DeepEquals Compare the resources based on resource type existence and its values as well
// False in case anyone of the resources is nil
// False in case resource length differs
// False in case resource type existed in left Resource not exist in right Resource
// False in case resource type value differs
// True in case when all resource type and its values of left Resource matches with right Resource
func DeepEquals(left, right *Resource) bool { _ = "STUB: not implemented"; return false }

// MatchAny returns true if at least one type in the defined resource exists in the other resource.
// False if none of the types exist in the other resource.
// A nil resource is treated as an empty resource (no types defined) and returns false
// Values are not considered during the checks
func (r *Resource) MatchAny(other *Resource) bool { _ = "STUB: not implemented"; return false }

// Compare the resources equal returns the specific values for following cases:
// left  right  return
// nil   nil    true
// nil   <set>  false
// nil zero res true
// <set>   nil    false
// zero res nil true
// <set> <set>  true/false  *based on the individual Quantity values
func EqualsOrEmpty(left, right *Resource) bool { _ = "STUB: not implemented"; return false }

// Multiply the resource by the integer ratio returning a new resource.
// Result is protected from overflow (positive and negative).
// A nil resource passed in returns a new empty resource (zero)
func Multiply(base *Resource, ratio int64) *Resource {
	_ = "STUB: not implemented"

	// shortcut nil or zero input
	return nil
}

// Multiply the resource by the floating point ratio returning a new resource.
// The result is rounded down to the nearest integer value after the multiplication.
// Result is protected from overflow (positive and negative).
// A nil resource passed in returns a new empty resource (zero)
func MultiplyBy(base *Resource, ratio float64) *Resource { _ = "STUB: not implemented"; return nil }

// Return true if all quantities in larger > smaller
// Two resources that are equal are not considered strictly larger than each other.
func StrictlyGreaterThan(larger, smaller *Resource) bool { _ = "STUB: not implemented"; return false }

// keep track of the number of not equal values

// check the larger side, track non equality

// check the smaller side, track non equality

// at this point the resources are either equal or not
// if they are not equal larger is strictly larger than smaller

// Return true if all quantities in larger > smaller or if the two objects  are exactly the same.
func StrictlyGreaterThanOrEquals(larger, smaller *Resource) bool {
	_ = "STUB: not implemented"
	return false
}

// StrictlyGreaterThanOnlyExisting returns true if all quantities for types in the defined resource are greater than
// the quantity for the same type in smaller.
// Types defined in smaller that are not in the defined resource are ignored.
// Two resources that are equal are not considered strictly larger than each other.
func (r *Resource) StrictlyGreaterThanOnlyExisting(smaller *Resource) bool {
	_ = "STUB: not implemented"
	return false
}

// StrictlyGreaterThanOrEqualsOnlyExisting returns true if all quantities for types in the defined resource are greater than or equals
// the quantity for the same type in smaller.
// Types defined in smaller that are not in the defined resource are ignored.
func (r *Resource) StrictlyGreaterThanOrEqualsOnlyExisting(smaller *Resource) bool {
	_ = "STUB: not implemented"
	return false
}

// internalStrictlyOnlyExisting When doEqualsCheck is false, it returns true if all quantities for types in the defined resource are greater than
// the quantity for the same type in smaller. When doEqualsCheck is true, it returns true if all quantities for types in the defined resource are greater than
// or equals the quantity for the same type in smaller.
// Types defined in smaller that are not in the defined resource are ignored.
func (r *Resource) internalStrictlyOnlyExisting(smaller *Resource, doEqualsCheck bool) bool {
	_ = "STUB: not implemented"
	return false
}

// keep track of the number of not equal values

// keep track of the number of equal values

// Is larger and smaller completely disjoint?

// Is all resource in larger greater than zero?

// even when smaller is empty, all resource type in larger should be greater than zero

// when smaller is not empty

// at least one common resource type is there

// larger and smaller is completely disjoint. none of the resource match.

// Have at least one quantity > 0, and no quantities < 0
// A nil resource is not strictly greater than zero.
func StrictlyGreaterThanZero(larger *Resource) bool { _ = "STUB: not implemented"; return false }

// ComponentWiseMin returns a new Resource with the smallest value for each quantity in the Resources
// If either Resource passed in is nil the other Resource is returned
// If a Resource type is missing from one of the Resource, it is considered empty and the quantity from the other Resource is returned
func ComponentWiseMin(left, right *Resource) *Resource { _ = "STUB: not implemented"; return nil }

// MergeIfNotPresent Returns a new Resource by merging resource type values present in right with left
// only if resource type not present in left.
// If either Resource passed in is nil the other Resource is returned
// If a Resource type is missing from one of the Resource, it is considered empty and the quantity from the other Resource is returned
func MergeIfNotPresent(left, right *Resource) *Resource { _ = "STUB: not implemented"; return nil }

// ComponentWiseMinOnlyExisting Returns a new Resource with the smallest value for resource type
// existing only in left but not vice versa.
func ComponentWiseMinOnlyExisting(left, right *Resource) *Resource {
	_ = "STUB: not implemented"
	return nil
}

func (r *Resource) HasNegativeValue() bool { _ = "STUB: not implemented"; return false }

// IsEmpty returns true if the resource is nil or has no component resources specified.
func (r *Resource) IsEmpty() bool { _ = "STUB: not implemented"; return false }

// Returns a new resource with the largest value for each quantity in the resources
// If either resource passed in is nil a zero resource is returned
func ComponentWiseMax(left, right *Resource) *Resource { _ = "STUB: not implemented"; return nil }

// Check that the whole resource is zero
// A nil or empty resource is zero (contrary to StrictlyGreaterThanZero)
func IsZero(zero *Resource) bool { _ = "STUB: not implemented"; return false }

// CalculateAbsUsedCapacity returns absolute used as a percentage, a positive integer value, for each defined resource
// named in the capacity comparing usage to the capacity.
// If usage is 0 or below 0, absolute used is always 0
// if capacity is 0 or below 0, absolute used is always 100
// if used is larger than capacity a value larger than 100 can be returned. The percentage value returned is capped at
// math.MaxInt32 (resolved value 2147483647)
func CalculateAbsUsedCapacity(capacity, used *Resource) *Resource {
	_ = "STUB: not implemented"
	return nil
}

// track this for troubleshooting only

// used is 0 or below nothing is used -> 0%
// below 0 should never happen

// capacity is 0 or below any usage is full -> 100% (prevents divide by 0)
// below 0 should never happen

// calculate percentage: never wraps, could overflow int64 due to percentage conversion ONLY

// we really do not want to show a percentage value that is larger than a 32-bit integer.
// even that is already really large and could easily lead to UI render issues.

// DominantResourceType calculates the most used resource type based on the ratio of used compared to
// the capacity. If a capacity type is set to 0 assume full usage.
// Dominant type should be calculated with queue usage and capacity. Queue capacities should never
// contain 0 values when there is a usage also, however in the root queue this could happen. If the
// last node reporting that resource was removed but not everything has been updated.
// immediately
// Ignores resources types that are used but not defined in the capacity.
func (r *Resource) DominantResourceType(capacity *Resource) string {
	_ = "STUB: not implemented"
	return ""
}

// calculate the ratio between usage and capacity
// ratio should be somewhere between 0 and 1, but do not restrict
// handle 0 values specifically just to be safe should never happen

// no usage, no cap: consider empty

// usage, no cap: fully used

// both not zero calculate ratio

// if we have exactly the same use the latest one

func (r *Resource) TypeMatching(other *Resource) uint64 { _ = "STUB: not implemented"; return 0 }

// CompUsageRatioSpecificTypes Compare the left and right resources based on the ask resources.
// Collect resource types of both left and right resources from ask resource perspective and ignore others.
// Sort the shares for the collected resource types in increasing order and decide the largest resource
// by comparing each share starting from last index to 0th index.
func CompUsageRatioSpecificTypes(left, right, total, specificTypes *Resource) int {
	_ = "STUB: not implemented"
	return 0
}

// fall back to usual way of comparing usage shares.
