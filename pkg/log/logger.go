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

package log

import (
	"sync"
	"sync/atomic"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var once sync.Once
var logger *zap.Logger
var zapConfigs *zap.Config

// LoggerHandle is used to efficiently look up logger references
type LoggerHandle struct {
	id   int
	name string
}

func (h LoggerHandle) String() string {
	_ = "STUB: not implemented"

	// Logger constants for configuration
	return ""
}

const (
	nullLogger  = ""
	defaultLog  = "log.level"
	logPrefix   = "log."
	levelSuffix = ".level"
)

// Defined loggers: when adding new loggers, ids must be sequential, and all must be added to the loggers slice in the same order
var (
	Core                        = &LoggerHandle{id: 0, name: "core"}
	Test                        = &LoggerHandle{id: 1, name: "test"}
	Deprecation                 = &LoggerHandle{id: 2, name: "deprecation"}
	Config                      = &LoggerHandle{id: 3, name: "core.config"}
	Entrypoint                  = &LoggerHandle{id: 4, name: "core.entrypoint"}
	Events                      = &LoggerHandle{id: 5, name: "core.events"}
	OpenTracing                 = &LoggerHandle{id: 6, name: "core.opentracing"}
	Resources                   = &LoggerHandle{id: 7, name: "core.resources"}
	REST                        = &LoggerHandle{id: 8, name: "core.rest"}
	RMProxy                     = &LoggerHandle{id: 9, name: "core.rmproxy"}
	RPC                         = &LoggerHandle{id: 10, name: "core.rpc"}
	Metrics                     = &LoggerHandle{id: 11, name: "core.metrics"}
	Scheduler                   = &LoggerHandle{id: 12, name: "core.scheduler"}
	SchedAllocation             = &LoggerHandle{id: 13, name: "core.scheduler.allocation"}
	SchedApplication            = &LoggerHandle{id: 14, name: "core.scheduler.application"}
	SchedAppUsage               = &LoggerHandle{id: 15, name: "core.scheduler.application.usage"}
	SchedContext                = &LoggerHandle{id: 16, name: "core.scheduler.context"}
	SchedFSM                    = &LoggerHandle{id: 17, name: "core.scheduler.fsm"}
	SchedHealth                 = &LoggerHandle{id: 18, name: "core.scheduler.health"}
	SchedNode                   = &LoggerHandle{id: 19, name: "core.scheduler.node"}
	SchedPartition              = &LoggerHandle{id: 20, name: "core.scheduler.partition"}
	SchedPreemption             = &LoggerHandle{id: 21, name: "core.scheduler.preemption"}
	SchedQueue                  = &LoggerHandle{id: 22, name: "core.scheduler.queue"}
	SchedReservation            = &LoggerHandle{id: 23, name: "core.scheduler.reservation"}
	SchedUGM                    = &LoggerHandle{id: 24, name: "core.scheduler.ugm"}
	SchedNodesUsage             = &LoggerHandle{id: 25, name: "core.scheduler.nodesusage"}
	Security                    = &LoggerHandle{id: 26, name: "core.security"}
	Utils                       = &LoggerHandle{id: 27, name: "core.utils"}
	Diagnostics                 = &LoggerHandle{id: 28, name: "core.diagnostics"}
	SchedQuotaChangePreemption  = &LoggerHandle{id: 29, name: "core.scheduler.preemption.quotachange"}
	SchedRequiredNodePreemption = &LoggerHandle{id: 29, name: "core.scheduler.preemption.requirednode"}
)

// this tracks all the known logger handles, used to preallocate the real logger instances when configuration changes
var loggers = []*LoggerHandle{
	Core, Test, Deprecation, Config, Entrypoint, Events, OpenTracing, Resources, REST, RMProxy, RPC, Metrics,
	Scheduler, SchedAllocation, SchedApplication, SchedAppUsage, SchedContext, SchedFSM, SchedHealth, SchedNode,
	SchedPartition, SchedPreemption, SchedQueue, SchedReservation, SchedUGM, SchedNodesUsage, Security, Utils, Diagnostics, SchedQuotaChangePreemption,
}

// structure to hold all current logger configuration state
type loggerConfig struct {
	loggers []*zap.Logger
}

// tracks the currently used set of loggers; replaced completely whenever configuration changes
var currentLoggerConfig = atomic.Pointer[loggerConfig]{}

// Log retrieves a named logger
func Log(handle *LoggerHandle) *zap.Logger { _ = "STUB: not implemented"; return nil }

// createLogger creates a new, named logger that has log levels filtered based on the given configuration.
// levelMap contains a mapping of fully-qualified logger names to log levels
func createLogger(levelMap map[string]zapcore.Level, name string) *zap.Logger {
	_ = "STUB: not implemented"
	return nil
}

// loggerLevel computes the log level that should be associated with an arbitrarily named logger.
// The levelMap is used to look up the level. If not found, the parent logger is looked up until no further
// parents can be tried, consulting levelMap for each possible match. For example, given a logger named
// core.context.cache, the following keys will be looked up in levelMap:
//
//	"core.context.cache"
//	"core.context"
//	"core"
//	"" (default logger)
//
// The first key that returns a match determines the log level returned. This allows a level of
// "core" to control all the child loggers as well if there is not a more specific override.
// If no configuration can be found, even for the default empty logger, InfoLevel will be returned.
func loggerLevel(levelMap map[string]zapcore.Level, name string) zapcore.Level {
	_ = "STUB: not implemented"
	return *new(zapcore.Level)
}

// parentLogger returns the name of the parent logger or the empty string "" if no parent exists.
// Loggers are named with periods (.) as separators; i.e. the parent logger of "a.b.c" is "a.b", the parent of
// "a.b" is "a", and the parent of "a" is "".
func parentLogger(name string) string { _ = "STUB: not implemented"; return "" }

// no remaining periods; parent is the null logger

func initLogger() { _ = "STUB: not implemented"; return }

// If a global logger is not found, this could be either scheduler-core
// is running as a deployment mode, or running with another non-go code
// shim. In this case, we need to create our own logger.

// this should really not happen so just write to stdout and set a Nop logger

// initialize sub-loggers

func InitializeLogger(log *zap.Logger, zapConfig *zap.Config) { _ = "STUB: not implemented"; return }

// Returns true if the logger is a noop.
// Logger is a noop means the logger has not been initialized yet.
// This usually means a global logger is not set in the given context,
// see more at zap.ReplaceGlobals(). If a shim presets a global logger in
// the context, yunikorn-core can simply reuse it.
func isNopLogger(logger *zap.Logger) bool { _ = "STUB: not implemented"; return false }

// Create a log config to keep full control over
// LogLevel set to DEBUG, Encodes for console, Writes to stderr,
// Enables development mode (DPanicLevel),
// Print stack traces for messages at WarnLevel and above
func createConfig() *zap.Config { _ = "STUB: not implemented"; return nil }

// note: https://godoc.org/go.uber.org/zap/zapcore#EncoderConfig
// only EncodeName is optional all others must be set

func GetZapConfigs() *zap.Config {
	_ = "STUB: not implemented"

	// UpdateLoggingConfig is used to reconfigure logging. This uses config keys of the form log.{logger}.level={level}.
	// The default level is set by log.level={level}. The {level} value can be either numeric (-1 through 5), or
	// textual (DEBUG, INFO, WARN, ERROR, DPANIC, PANIC, or ERROR). See zapcore documentation for more details.
	return nil
}

func UpdateLoggingConfig(config map[string]string) { _ = "STUB: not implemented"; return }

// initLoggingConfig replaces the existing set of loggers with new ones configured according to the given
// configuration. All keys of the form "log.{name}.level" will be parsed and a map of logger name -> logger level
// will be created. For each defined logger handle (see above), a new logger instance is created using the
// most specific configuration found. For example, a logger named "a.b.c" will be configured by "log.a.b.c.level".
// If this key does not exist, "a.b" will be consulted, then "a", and finally "". If no configuration is found for a
// given key, Info will be used. Finally, the finest log level specified in any configuration will be used to set the
// zap log level of the root logger. So if two loggers (one INFO, and one DEBUG) are configured, the root logger will
// be set to DEBUG level. If both loggers were at INFO level, the root logger would be set to INFO.
// Each configured logger will filter log messages at its own level by wrapping the underlying zap.Core implementation
// with one that checks the enabled log level first.
func initLoggingConfig(config map[string]string) { _ = "STUB: not implemented"; return }

// override default level if found (log.level key)

// parse out log entries and build level map

// disallow spaces and double periods

// ensure config key starts with "log."

// / ensure config key ends with ".level"

// if level is a valid log level, store it in the level map

// compute the finest log level necessary to allow all loggers to succeed

// create each configured logger and initialize the overall configuration

// update the root zap logger level

// atomically update the set of loggers

// parseLevel parses a textual (or numeric) log level into a zapcore.Level instance. Both numeric (-1 <= level <= 5)
// and textual (DEBUG, INFO, WARN, ERROR, DPANIC, PANIC, FATAL) are supported.
func parseLevel(level string) *zapcore.Level {
	_ = "STUB: not implemented"
	// parse text
	return nil
}

// parse numeric

// Validate levelNum is within valid zapcore.Level range before conversion

// parse failed
