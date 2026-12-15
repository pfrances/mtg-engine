//go:build !race

package sim_test

// raceDetector is whether the tests run under the race detector (go test -race), which plays a game several times slower.
const raceDetector = false
