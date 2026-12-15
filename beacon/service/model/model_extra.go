//go:build !enterprise

package model

// extraModels keeps Community migrations free of Enterprise-only tables.
func extraModels() []interface{} {
	return nil
}
