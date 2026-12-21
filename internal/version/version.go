// Package version holds the version of the running engine.
package version

// Engine is the version of this engine: the version that the next release will have. It is
// set here when releasing, never injected at build time, so that every build carries a
// version that the ranges of profiles and components can accept.
const Engine = "1.0.0-rc.1"
