package config

// Config 应用配置结构体
type Config struct {
	ServerPort string `mapstructure:"SERVER_PORT"`
	DBPath     string `mapstructure:"DB_PATH"`
	JWTSecret  string `mapstructure:"JWT_SECRET"`
}