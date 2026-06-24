package db

import (
	_ "github.com/lib/pq"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

func New(datasource string) sqlx.SqlConn {
	return sqlx.NewSqlConn("postgres", datasource)
}
