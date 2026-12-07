//go:build race

package app

// raceSlowdown is how much slower the race detector makes code, for timing budgets.
const raceSlowdown = 10
