// Package shutdown provides graceful shutdown coordination for Project-T
// services. It maintains a list of named closers, closes them in reverse
// order of registration (LIFO), logs each step, and can block until a
// termination signal is received.
//
// Architecture: this is a Layer 1 package that depends only on the standard
// library. It must not import any other internal package.
package shutdown
