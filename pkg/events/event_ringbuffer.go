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

package events

import (
	"github.com/apache/yunikorn-core/pkg/locking"
	"github.com/apache/yunikorn-scheduler-interface/lib/go/si"
)

type eventRange struct {
	start uint64
	end   uint64
}

// eventRingBuffer A specialized circular buffer to store event objects.
//
// Unlike regular circular buffers, existing entries are never directly removed
// and new entries can be added if the buffer is full.
// In this case, the oldest entry is overwritten and can be collected by the GC.
// Each event has an ID; however, this mapping is not stored directly.
// If needed, we calculate the id of the event based on slice positions.
//
// Retrieving the records can be achieved with GetEventsFromID.
type eventRingBuffer struct {
	events       []*si.EventRecord
	capacity     uint64 // capacity of the buffer
	head         uint64 // position of the next element (no tail since we don't remove elements)
	full         bool   // indicates whether the buffer if full - once it is, it stays full unless the buffer is resized
	id           uint64 // unique id of an event record
	lowestId     uint64 // lowest id of an event record available in the buffer at any given time
	resizeOffset uint64 // used to aid the calculation of id->pos after resize (see id2pos)

	locking.RWMutex
}

// Add adds an event to the ring buffer. If the buffer is full, the oldest element is overwritten.
// This method never fails.
func (e *eventRingBuffer) Add(event *si.EventRecord) { _ = "STUB: not implemented"; return }

// GetRecentEvents returns the most recent "count" elements from the ring buffer.
// It is allowed for "count" to be larger than the number of elements.
func (e *eventRingBuffer) GetRecentEvents(count uint64) []*si.EventRecord {
	_ = "STUB: not implemented"
	return nil
}

// GetEventsFromID returns "count" number of event records from id if possible. The id can be determined from
// the first call of the method - if it returns nothing because the id is not in the buffer, the lowest valid
// identifier is returned which can be used to get the first batch.
// If the caller does not want to pose limit on the number of events returned, "count" must be set to a high
// value, e.g. math.MaxUint64.
func (e *eventRingBuffer) GetEventsFromID(id uint64, count uint64) ([]*si.EventRecord, uint64, uint64) {
	_ = "STUB: not implemented"
	return nil, 0, 0
}

// getEventsFromID unlocked version of GetEventsFromID
func (e *eventRingBuffer) getEventsFromID(id uint64, count uint64) ([]*si.EventRecord, uint64, uint64) {
	_ = "STUB: not implemented"
	return nil, 0, 0
}

// limit count to the capacity

// possible wrap case full buffer and pos after or on the current head

// first range never passes the end of the slice

// second range only if still events left to fetch

// never fetch pass the current head

// no wrapping: either limited by head position or by the count

// GetLastEventID returns the value of the unique id counter.
// If the buffer is empty, it returns 0.
func (e *eventRingBuffer) GetLastEventID() uint64 { _ = "STUB: not implemented"; return 0 }

// unlocked version of GetLastEventID()
func (e *eventRingBuffer) getLastEventID() uint64 { _ = "STUB: not implemented"; return 0 }

// e.id is the next ID to be used

// getEntriesFromRanges retrieves the event records based on pre-calculated ranges. We have two
// ranges if the buffer is full and the requested start position is behind the current head.
// Example: a buffer of capacity 20 is wrapped, head is at 10, and we want events from position 15. This means
// two ranges (15->20, 0->9).
func (e *eventRingBuffer) getEntriesFromRanges(r1, r2 *eventRange) []*si.EventRecord {
	_ = "STUB: not implemented"
	return nil
}

// id2pos translates the unique event ID to an index in the event slice.
// If the event is present, the position will be returned and the found flag will be true.
// If the event ID is not present, the position returned is 0 and the flag is false.
func (e *eventRingBuffer) id2pos(id uint64) (uint64, bool) {
	_ = "STUB: not implemented"
	// id out of range?
	return 0, false
}

// resizeOffset tells how many elements were "shifted out" after resizing the buffer
// eg a buffer with 10 elements is full, then gets resized to 6
// the first element at index 0 is no longer 0 or the multiples of 10, but 4, 16, 22, etc.

// getLowestID returns the current lowest available id in the buffer.
func (e *eventRingBuffer) getLowestID() uint64 { _ = "STUB: not implemented"; return 0 }

func newEventRingBuffer(capacity uint64) *eventRingBuffer { _ = "STUB: not implemented"; return nil }

// called from Resize(), this function updates the lowest event id available in the buffer
func (e *eventRingBuffer) updateLowestID(beginSize, endSize uint64) {
	_ = "STUB: not implemented"
	// if buffer size is increasing, lowestId stays the same
	return
}

// bufferSize is shrinking
// if the number of events is < newSize, then no change

// number of events > newSize => get last 'newSize' events

// Resize resizes the existing ring buffer
// this method will be called upon configuration reload
func (e *eventRingBuffer) Resize(newSize uint64) { _ = "STUB: not implemented"; return }

// Calculate the index from where to start copying (the oldest event)

// Copy existing events to the new buffer
// We determine the range of elements to copy based on the relative positions of the head and tail in the circular buffer.
// If the tail is ahead of the head (wrap-around scenario), we copy in two steps to ensure the correct order.
