package db

import (
	"fmt"
	"mcp-zero-test/internal/config"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type DB struct {
	sqlx.SqlConn
}

func NewDB(c config.MySQLConfig) (*DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=%v&loc=%s",
		c.Username, c.Password, c.Host, c.Port, c.Database, c.Charset, c.ParseTime, c.Loc)

	conn := sqlx.NewMysql(dsn)

	return &DB{
		SqlConn: conn,
	}, nil
}