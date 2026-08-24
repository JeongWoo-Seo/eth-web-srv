package config

import (
	"context"
	"os"

	"github.com/ethereum/go-ethereum/log"
	"github.com/spf13/viper"
)

type Config struct {
	Service          string `mapstructure:"SERVICE"`
	Env              string `mapstructure:"ENV"`
	ServerHost       string `mapstructure:"SERVER_HOST"`
	ServerPort       string `mapstructure:"SERVER_PORT"`
	JwtSecret        string `mapstructure:"JWT_SECRET"`
	TokenTimeout     string `mapstructure:"TOKEN_TIMEOUT"`
	GRPCPort         string `mapstructure:"GRPC_PORT"`
	GrpcClientId     string `mapstructure:"GRPC_CLIENT_ID"`
	GrpcClinetSecret string `mapstructure:"GRPC_CLIENT_SECRET"`
}

func LoadConfig(ctx context.Context) *Config {
	viper.AddConfigPath(".")
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")

	viper.AutomaticEnv()
	if err := viper.ReadInConfig(); err != nil {
		log.Warn("config file not found, using environment variables", "error", ctx, err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		log.Error("failed to unmarshal configuration", ctx, err)
		os.Exit(1)
	}

	log.Info("configuration loaded successfully", ctx)
	return &config
}
