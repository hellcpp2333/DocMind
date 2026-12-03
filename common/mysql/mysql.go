package mysql

import (
	"fmt"
	"time"

	"DocMind/config"
	"DocMind/model"

	"github.com/gin-gonic/gin"
	mysqlDriver "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// Open creates a configured GORM database handle without mutating package state.
func Open(cfg config.MysqlConfig, debug bool) (*gorm.DB, error) {
	dsn := buildDSN(cfg)
	gormLogger := logger.Default
	if debug {
		gormLogger = gormLogger.LogMode(logger.Info)
	}

	db, err := gorm.Open(mysqlDriver.New(mysqlDriver.Config{
		DSN:                       dsn,
		DefaultStringSize:         256,
		DisableDatetimePrecision:  true,
		DontSupportRenameIndex:    true,
		DontSupportRenameColumn:   true,
		SkipInitializeWithVersion: false,
	}), &gorm.Config{Logger: gormLogger})
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql database: %w", err)
	}
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	return db, nil
}

// InitMysql preserves the existing package-level database API used by DAOs.
func InitMysql() error {
	conf := config.GetConfig()
	db, err := Open(conf.MysqlConfig, gin.Mode() == gin.DebugMode)
	if err != nil {
		return err
	}
	if err := Migrate(db); err != nil {
		_ = closeDB(db)
		return err
	}
	DB = db
	return nil
}

func Migrate(db *gorm.DB) error {
	if db == nil {
		return fmt.Errorf("database handle is nil")
	}
	return db.AutoMigrate(
		new(model.User),
		new(model.Session),
		new(model.Message),
		new(model.RAGDocument),
	)
}

func Close() error {
	if DB == nil {
		return nil
	}
	err := closeDB(DB)
	DB = nil
	return err
}

func InsertUser(user *model.User) (*model.User, error) {
	if DB == nil {
		return user, fmt.Errorf("mysql is not initialized")
	}
	if user == nil {
		return nil, fmt.Errorf("user is nil")
	}
	return user, DB.Create(user).Error
}

func GetUserByUsername(username string) (*model.User, error) {
	if DB == nil {
		return nil, fmt.Errorf("mysql is not initialized")
	}
	user := new(model.User)
	err := DB.Where("username = ?", username).First(user).Error
	return user, err
}

func buildDSN(cfg config.MysqlConfig) string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=true&loc=Local",
		cfg.MysqlUser,
		cfg.MysqlPassword,
		cfg.MysqlHost,
		cfg.MysqlPort,
		cfg.MysqlDatabaseName,
		cfg.MysqlCharset,
	)
}

func closeDB(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
