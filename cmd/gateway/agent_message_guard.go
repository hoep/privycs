package main

import (
	"runtime/debug"

	"github.com/hoep/privycs/pkg/logger"
)

// safelyHandle runs the handling of one agent message. A panic there would
// otherwise end the whole gateway: one malformed message of one site would take
// every site offline. The message is dropped and the cause logged.
func safelyHandle(agentID, msgType string, handle func()) {
	defer func() {
		if r := recover(); r != nil {
			logger.Error("Message %s from agent %s could not be processed: %v\n%s", msgType, agentID, r, debug.Stack())
		}
	}()
	handle()
}
