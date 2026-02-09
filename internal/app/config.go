package app

import "time"

type Config struct {
	PageSize        int
	ConnectTimeout  time.Duration
	ListTimeout     time.Duration
	DistinctTimeout time.Duration
	QueryTimeout    time.Duration
	Clipboard       Clipboard
}

func DefaultConfig() Config {
	return Config{
		PageSize:        50,
		ConnectTimeout:  10 * time.Second,
		ListTimeout:     10 * time.Second,
		DistinctTimeout: 5 * time.Second,
		QueryTimeout:    30 * time.Second,
	}
}
