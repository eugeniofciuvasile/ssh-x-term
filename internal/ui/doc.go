// Package ui coordinates the full-screen SXT workspace.
//
// Model.Update owns mutable application state. Commands perform blocking work
// and return messages to the update thread. A terminal component identifies
// one shell generation, so switching tabs cannot redirect asynchronous output.
// Model.View only renders the current state. Keep timers, clipboard operations
// and filesystem access out of view methods.
package ui
