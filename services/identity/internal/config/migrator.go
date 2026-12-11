package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type MigratorConfig struct {
	Database DatabaseConfig
}

func LoadMigrator() (MigratorConfig, error) {
	host := strings.TrimSpace(os.Getenv("IDENTITY_MIGRATOR_DB_HOST"))
	if host == "" {
		return MigratorConfig{}, fmt.Errorf("empty IDENTITY_MIGRATOR_DB_HOST value")
	}

	dbPort := strings.TrimSpace(os.Getenv("IDENTITY_MIGRATOR_DB_PORT"))
	if dbPort == "" {
		return MigratorConfig{}, fmt.Errorf("empty IDENTITY_MIGRATOR_DB_PORT value")
	}

	if p, err := strconv.ParseInt(dbPort, 10, 32); err != nil || p < 1 || p > 65535 {
		return MigratorConfig{}, fmt.Errorf("incorrect IDENTITY_MIGRATOR_DB_PORT value")
	}

	name := strings.TrimSpace(os.Getenv("IDENTITY_MIGRATOR_DB_NAME"))
	if name == "" {
		return MigratorConfig{}, fmt.Errorf("empty IDENTITY_MIGRATOR_DB_NAME value")
	}

	user := strings.TrimSpace(os.Getenv("IDENTITY_MIGRATOR_DB_USER"))
	if user == "" {
		return MigratorConfig{}, fmt.Errorf("empty IDENTITY_MIGRATOR_DB_USER value")
	}

	password := strings.TrimSpace(os.Getenv("IDENTITY_MIGRATOR_DB_PASSWORD"))
	if password == "" {
		return MigratorConfig{}, fmt.Errorf("empty IDENTITY_MIGRATOR_DB_PASSWORD value")
	}

	mode := strings.TrimSpace(os.Getenv("IDENTITY_MIGRATOR_DB_SSLMODE"))
	if mode == "" {
		return MigratorConfig{}, fmt.Errorf("empty IDENTITY_MIGRATOR_DB_SSLMODE value")
	}

	return MigratorConfig{
		Database: DatabaseConfig{
			Host:     host,
			Port:     dbPort,
			Name:     name,
			User:     user,
			Password: password,
			SSLMode:  mode,
		},
	}, nil
}
