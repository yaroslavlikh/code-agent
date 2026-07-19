package client

import "time"

// Config содержит настройки HTTP-клиента для взаимодействия с оркестратором.
type Config struct {
	BaseURL               string        `toml:"base_url"`
	Timeout               time.Duration `toml:"timeout"`
	IdleConnTimeout       time.Duration `toml:"idle_conn_timeout"`
	DialTimeout           time.Duration `toml:"dial_timeout"`
	KeepAlive             time.Duration `toml:"keep_alive"`
	TLSHandshakeTimeout   time.Duration `toml:"tls_handshake_timeout"`
	ResponseHeaderTimeout time.Duration `toml:"response_header_timeout"`
	ExpectContinueTimeout time.Duration `toml:"expect_continue_timeout"`
	MaxIdleConns          int           `toml:"max_idle_conns"`
	MaxIdleConnsPerHost   int           `toml:"max_idle_conns_per_host"`
}

func DefaultConfig() *Config {
	return &Config{
		BaseURL:               "http://localhost:8080",
		Timeout:               10 * time.Second,
		IdleConnTimeout:       90 * time.Second,
		DialTimeout:           30 * time.Second,
		KeepAlive:             30 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 10 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		MaxIdleConns:          50,
		MaxIdleConnsPerHost:   30,
	}
}
