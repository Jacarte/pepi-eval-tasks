// Package config reads key=value settings and gives typed access to them.
package config

import (
	"errors"
	"io"
)

// Config holds the settings read by Parse.
type Config struct{}

// Parse reads settings from r, following the rules in SPEC.md.
func Parse(r io.Reader) (*Config, error) {
	return nil, errors.New("not implemented")
}

// String returns the value of key, or def when the key is absent.
func (c *Config) String(key, def string) string {
	return def
}

// Int returns the integer value of key, or def when the key is absent.
func (c *Config) Int(key string, def int) (int, error) {
	return def, errors.New("not implemented")
}

// Bool returns the boolean value of key, or def when the key is absent.
func (c *Config) Bool(key string, def bool) (bool, error) {
	return def, errors.New("not implemented")
}
