package licensechecker

import "theseus.local/licensechecker/model"

// ParseJSON reads any JSON value relative to the captured cwd; failures are data.
func (c *Checker) ParseJSON(path model.Value) model.Value { return c.loader.Load(path) }
