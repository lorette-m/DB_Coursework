package backend

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"gopkg.in/ini.v1"
)

var DB *pgxpool.Pool

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string
}

func LoadConfig() (*DBConfig, error) {
	cfg, err := ini.Load("config.ini")
	if err != nil {
		return nil, err
	}

	return &DBConfig{
		Host:     cfg.Section("").Key("host").String(),
		Port:     cfg.Section("").Key("port").String(),
		User:     cfg.Section("").Key("user").String(),
		Password: cfg.Section("").Key("password").String(),
		Database: cfg.Section("").Key("database").String(),
	}, nil
}

func ConnectDB() error {
	conf, err := LoadConfig()
	if err != nil {
		return fmt.Errorf("can't load config.ini: %w", err)
	}

	//url := "postgres://postgres:0805@localhost:5432/new_one"
	url := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s",
		conf.User,
		conf.Password,
		conf.Host,
		conf.Port,
		conf.Database,
	)
	pool, err := pgxpool.New(context.Background(), url)
	if err != nil {
		return err
	}

	DB = pool
	return nil
}

func CloseDB() {
	DB.Close()
}
