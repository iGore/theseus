// Package installed represents the resolved local npm graph.
package installed

import "math"

type Options struct {
	Depth *float64
	Dev   bool
	Log   func(string, string)
}

func CloneOptions(o Options) Options {
	depth := math.Inf(1)
	if o.Depth != nil {
		depth = math.Max(0, *o.Depth)
	}
	o.Depth = &depth
	return o
}
