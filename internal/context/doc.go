// Package context defines typed key/value helpers for propagating request
// metadata through Go contexts across the Project-T platform.
//
// Each accessor pair (With*/get*) is backed by an unexported ctxKey type so
// that keys cannot collide with those defined in other packages. Getters
// return the zero value ("") when a key is absent.
//
// Architecture: this is a Layer 0 leaf package. It depends only on the Go
// standard library and must not import any other internal package.
package context
