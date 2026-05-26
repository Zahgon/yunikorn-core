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

package objects

import (
	"time"
)

type reservation struct {
	appID    string
	nodeID   string
	allocKey string
	// these references must ONLY be used for alloc, node and application removal otherwise
	// the reservations cannot be removed and scheduling might be impacted.
	app        *Application
	node       *Node
	alloc      *Allocation
	createTime time.Time
}

// The reservation inside the scheduler. A reservation object is never mutated and does not use locking.
// The key depends on where the reservation was made (node or app).
// appBased must be true for a reservation for an app and false for a reservation on a node
func newReservation(node *Node, app *Application, alloc *Allocation, appBased bool) *reservation {
	_ = "STUB: not implemented"
	return nil
}

func (r *reservation) String() string { _ = "STUB: not implemented"; return "" }

// GetObjects returns the objects that created the reservation.
// None of the returned values will be nil unless the reservation itself is nil
func (r *reservation) GetObjects() (*Node, *Application, *Allocation) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}
