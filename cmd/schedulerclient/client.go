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

package main

import (
	"log"
)

const (
	address = "localhost:3333"
)

func main() {
	if err := runApp(); err != nil {
		log.Fatalf("error: %v", err)
	}
}

func runApp() error {
	_ = "STUB: not implemented"
	// Set up a connection to the server.
	return nil
}

// Connect to server and send streaming
// first goroutine sends requests

// second goroutine receives data from stream
// and saves result in max variable
//
// if stream is finished it closes done channel

// third goroutine closes done channel
// if context is done
