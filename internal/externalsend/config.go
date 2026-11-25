package externalsend

import (
	"errors"
	"strconv"
)

type Config struct {
	Enabled                    bool
	Limits                     Limits
	QueryPerSecond, MaxPending int
}

func DefaultConfig() Config {
	return Config{Limits: DefaultLimits(), QueryPerSecond: 2, MaxPending: 32}
}

// ParseConfig accepts only named, bounded settings; it never reads inherited
// environment itself or includes operator-provided strings in diagnostics.
func ParseConfig(get func(string) string) (Config, error) {
	c := DefaultConfig()
	switch get("DW_EXTERNAL_SEND_RECEIPT_V1_ENABLED") {
	case "", "0":
	case "1":
		c.Enabled = true
	default:
		return c, errors.New("external_send_enabled_invalid")
	}
	fields := []struct {
		name  string
		value *int
		max   int
	}{
		{"DW_EXTERNAL_SEND_MAX_RESULTS", &c.Limits.Total, 1000000},
		{"DW_EXTERNAL_SEND_MAX_PER_SENDER", &c.Limits.PerSender, 1000000},
		{"DW_EXTERNAL_SEND_MAX_PENDING", &c.Limits.Pending, 1000000},
		{"DW_EXTERNAL_SEND_QUERY_PER_SECOND", &c.QueryPerSecond, 100},
		{"DW_EXTERNAL_SEND_MAX_WAITERS", &c.MaxPending, 128},
	}
	for _, f := range fields {
		raw := get(f.name)
		if raw == "" {
			continue
		}
		n, e := strconv.Atoi(raw)
		if e != nil || n < 1 || n > f.max {
			return c, errors.New("external_send_limit_invalid")
		}
		*f.value = n
	}
	if !c.Valid() {
		return c, errors.New("external_send_limit_invalid")
	}
	return c, nil
}

func (c Config) Valid() bool {
	return c.Limits.Valid() && c.QueryPerSecond >= 1 && c.QueryPerSecond <= 100 && c.MaxPending >= 1 && c.MaxPending <= 128
}
