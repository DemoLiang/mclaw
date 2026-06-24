package db

import (
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

func New(datasource string) sqlx.SqlConn {
	return sqlx.NewSqlConn("postgres", datasource)
}
