package ui

import "time"

type DoubleClick struct {
	at     time.Time
	target int
}

func (d *DoubleClick) Register(target int, now time.Time, window time.Duration) (double bool) {
	double = target == d.target && !d.at.IsZero() && now.Sub(d.at) <= window
	d.at, d.target = now, target
	if double {
		d.at = time.Time{}
	}
	return double
}
