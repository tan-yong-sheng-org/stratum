// Package docslint holds the checks that keep the documentation in
// step with the code.
//
// The documentation in this repository is read by agents and by people,
// and it drifts: a component kind is added and the README keeps saying
// there are four, a config key is removed and the field reference keeps
// listing it. The checks in this package read the documentation and the
// code and compare them, so the drift fails a test instead of reaching
// a reader.
//
// The checks live in test files on purpose: they are a gate, not a
// library.
package docslint
