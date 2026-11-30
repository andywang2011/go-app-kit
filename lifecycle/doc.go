// Package lifecycle provides an Application-style closer registry for graceful
// shutdown. Callers Register named closers during startup; Shutdown runs them
// in LIFO order and aggregates errors.
//
// Design constraints:
//
//   - No global singleton: construct an Application (or use New) and pass it.
//   - Closers receive context.Context so shutdown can be deadline-bounded.
//   - Register is safe for concurrent use; Shutdown should be called once.
package lifecycle
