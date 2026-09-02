package config

import (
	"context"
	"os"

	"github.com/ethereum/go-ethereum/log"
	"github.com/spf13/viper"
)

type Config struct {
	Service           string `mapstructure:"SERVICE"`
	Env               string `mapstructure:"ENV"`
	ServerHost        string `mapstructure:"SERVER_HOST"`
	ServerPort        string `mapstructure:"SERVER_PORT"`
	JwtSecret         string `mapstructure:"JWT_SECRET"`
	TokenTimeout      string `mapstructure:"TOKEN_TIMEOUT"`
	GRPCPort          string `mapstructure:"GRPC_PORT"`
	GrpcClientId      string `mapstructure:"GRPC_CLIENT_ID"`
	GrpcClientSecret  string `mapstructure:"GRPC_CLIENT_SECRET"`
	GrpcTLSEnabled    bool   `mapstructure:"GRPC_TLS_ENABLED"`
	GrpcTLSCACert     string `mapstructure:"GRPC_TLS_CA_CERT"`
	GrpcTLSServerCert string `mapstructure:"GRPC_TLS_SERVER_CERT"`
	GrpcTLSServerKey  string `mapstructure:"GRPC_TLS_SERVER_KEY"`
}

func LoadConfig(ctx context.Context) *Config {
	//로컬환경 .env 파일 읽기
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")

	// .env가 있으면 읽음
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			log.Warn("failed to read config file", "error", err)
		}
	}

	// 환경변수 연결
	envKeys := []string{
		"SERVICE",
		"ENV",
		"SERVER_HOST",
		"SERVER_PORT",
		"JWT_SECRET",
		"TOKEN_TIMEOUT",
		"GRPC_PORT",
		"GRPC_CLIENT_ID",
		"GRPC_CLIENT_SECRET",
		"GRPC_TLS_ENABLED",
		"GRPC_TLS_CA_CERT",
		"GRPC_TLS_SERVER_CERT",
		"GRPC_TLS_SERVER_KEY",
	}

	//환경 변수 읽기 - 우선순위가 docker compose의 환경변수가 높음
	for _, key := range envKeys {
		if err := viper.BindEnv(key); err != nil {
			log.Error(
				"failed to bind environment variable",
				"key", key,
				"error", err,
			)
			os.Exit(1)
		}
	}

	var config Config

	if err := viper.Unmarshal(&config); err != nil {
		log.Error(
			"failed to unmarshal configuration",
			"error", err,
		)
		os.Exit(1)
	}

	log.Info("configuration loaded successfully")

	return &config
}
