// Package config implements a 12-factor configuration loader that reads
// settings from environment variables and applies sensible defaults.
//
// It uses os.LookupEnv (rather than os.Getenv) so that an explicitly empty
// environment value is preserved and distinguished from an unset variable.
//
// Architecture: this is a Layer 1 package that depends only on the Layer 0
// constants package and the standard library.
package config
