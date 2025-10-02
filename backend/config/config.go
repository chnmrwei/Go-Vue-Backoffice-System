package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config 保存应用程序配置
type Config struct {
	Database struct {
		Host     string
		Port     string
		User     string
		Password string
		Name     string
	}
	Server struct {
		Port string
	}
	JWT struct {
		Secret     string
		Expiration string
	}
}

// LoadConfig 从.env文件加载配置
func LoadConfig() (*Config, error) {
	err := godotenv.Load(".env")
	if err != nil {
		return nil, fmt.Errorf("error loading .env file: %w", err)
	}

	config := &Config{}

	// 数据库配置
	config.Database.Host = os.Getenv("DB_HOST")
	config.Database.Port = os.Getenv("DB_PORT")
	config.Database.User = os.Getenv("DB_USER")
	config.Database.Password = os.Getenv("DB_PASSWORD")
	config.Database.Name = os.Getenv("DB_NAME")

	// 服务器配置
	config.Server.Port = os.Getenv("SERVER_PORT")

	// JWT配置
	config.JWT.Secret = os.Getenv("JWT_SECRET")
	config.JWT.Expiration = os.Getenv("JWT_EXPIRATION")

	return config, nil
}

// GetDSN 返回数据库连接字符串
func (c *Config) GetDSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.Database.User,
		c.Database.Password,
		c.Database.Host,
		c.Database.Port,
		c.Database.Name)
}
