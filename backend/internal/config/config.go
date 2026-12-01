package config
// store go structs
// read env vars
// store those env vars in the structs
// reuse those structs in other files
// In a Go project, config.go is generally used to centralize application configuration so that different parts of your application can access settings from one place.

// For example, database credentials, server port, API keys, JWT secrets, and environment variables.

type Config struct {
}

// child structs
type Primary struct{
	Env string 	`koanf:"env" validate:"required"`

type ServerConfig struct{
	Port string `koanf:"port" validate:"required"`
	ReadTimeout int `koanf:"read_timeout" validate:"required"`
	WriteTimeout int `koanf:"write_timeout" validate:"required"`
	IdleTimeout int `koanf:"idle_timeout" validate:"required"`
	CORSAllowdOrigins []string `koanf:"cors_allowed_origins" validate:"required"`
}