// Package workerpool implements a bounded worker pool with graceful shutdown
// for Project-T services.
//
// A Pool runs a fixed number of worker goroutines that consume jobs from a
// bounded queue. Submit enqueues a job; Shutdown signals the workers to stop
// after draining in-flight and queued jobs, honouring a context deadline for
// the wait. The pool is safe for concurrent use by multiple goroutines.
//
// Architecture: this is a Layer 3 package that depends only on the standard
// library. It must not import any other internal package.
package workerpool
