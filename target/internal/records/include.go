// Package records projects installed nodes into ordered intermediate records.
package records

import (
	"fmt"
	"theseus/license-checker/internal/jsvalue"
)

func Include(schema jsvalue.Value, key string) (bool, error) {
	if schema.Kind == jsvalue.NullKind {
		return false, fmt.Errorf("TypeError: Cannot read properties of null (reading '%s')", key)
	}
	if (schema.Kind == jsvalue.ObjectKind || schema.Kind == jsvalue.ErrorKind) && schema.Object != nil {
		v, _ := schema.Object.Get(key)
		return !(v.Kind == jsvalue.BooleanKind && !v.Boolean), nil
	}
	return true, nil
}
