package bootstrap

import (
	"time"

	"github.com/spf13/viper"
)

// Snapshot is one immutable, validated configuration. Its reads are safe for
// concurrent use: nothing writes to it after Load or a reload built it.
// Keys are dotted paths such as "mysql.default.address", matched
// case-insensitively.
type Snapshot struct {
	v *viper.Viper
}

// Get returns the raw value of key, or nil.
func (s *Snapshot) Get(key string) any { return s.v.Get(key) }

// IsSet reports whether key has a value in some source or the environment.
func (s *Snapshot) IsSet(key string) bool { return s.v.IsSet(key) }

// String returns key as a string ("" when unset).
func (s *Snapshot) String(key string) string { return s.v.GetString(key) }

// Int returns key as an int (0 when unset or not a number).
func (s *Snapshot) Int(key string) int { return s.v.GetInt(key) }

// Int64 returns key as an int64.
func (s *Snapshot) Int64(key string) int64 { return s.v.GetInt64(key) }

// Bool returns key as a bool.
func (s *Snapshot) Bool(key string) bool { return s.v.GetBool(key) }

// Float64 returns key as a float64.
func (s *Snapshot) Float64(key string) float64 { return s.v.GetFloat64(key) }

// Duration returns key as a time.Duration ("1500ms", "2s"; a bare number is nanoseconds).
func (s *Snapshot) Duration(key string) time.Duration { return s.v.GetDuration(key) }

// StringSlice returns key as a list; an environment override is split on spaces.
func (s *Snapshot) StringSlice(key string) []string { return s.v.GetStringSlice(key) }

// UnmarshalKey decodes the subtree at key into out (mapstructure tags).
func (s *Snapshot) UnmarshalKey(key string, out any) error { return s.v.UnmarshalKey(key, out) }

// AllSettings returns a copy of the whole configuration as a nested map.
func (s *Snapshot) AllSettings() map[string]any {
	out := map[string]any{}
	mergeInto(out, s.v.AllSettings())
	return out
}
