package server

// Config содержит настройки сервера, такие как адрес привязки.
type Config struct {
	Bindaddr string `toml:"bindaddr"`
}
