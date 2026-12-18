package container

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func postgresDialector() gorm.Dialector {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=UTC",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)
	return postgres.Open(dsn)
}

func sqliteDatabasePath() string {
	if path := os.Getenv("DB_PATH"); path != "" {
		return path
	}
	return "./data/lorepier.db"
}

// OpenLoreHelmPairingDatabase connects to the existing migrated database
// without starting application services or running startup bootstrap actions.
func OpenLoreHelmPairingDatabase() (*gorm.DB, error) {
	var dialector gorm.Dialector
	switch os.Getenv("DB_DRIVER") {
	case "postgres":
		dialector = postgresDialector()
	case "sqlite":
		path, err := filepath.Abs(sqliteDatabasePath())
		if err != nil {
			return nil, err
		}
		dsn := url.URL{Scheme: "file", Path: path, RawQuery: "mode=rw&_busy_timeout=5000&_foreign_keys=on&_txlock=immediate"}
		dialector = sqlite.Open(dsn.String())
	default:
		return nil, fmt.Errorf("unsupported database driver for LoreHelm pairing")
	}
	return gorm.Open(dialector, &gorm.Config{
		Logger:  gormlogger.Discard,
		NowFunc: func() time.Time { return time.Now().UTC() },
	})
}
