//go:build !enterprise

package model

// extraModels keeps Community migrations free of edition-specific tables.
func extraModels() []interface{} {
	return nil
}
