package data

import (
	"database/sql"

	"goframework/internal/conf"

	_ "github.com/go-sql-driver/mysql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewGreeterRepo, NewStudentRepo)

// Data .
type Data struct {
	db *sql.DB
}

// NewData .
func NewData(c *conf.Data) (*Data, func(), error) {
	db, err := sql.Open(c.Database.Driver, c.Database.Source)
	if err != nil {
		return nil, nil, err
	}

	// 测试连接
	if err := db.Ping(); err != nil {
		return nil, nil, err
	}

	// 设置连接池
	db.SetMaxIdleConns(10)
	db.SetMaxOpenConns(100)

	cleanup := func() {
		log.Info("closing the data resources")
		_ = db.Close()
	}
	
	return &Data{db: db}, cleanup, nil
}
