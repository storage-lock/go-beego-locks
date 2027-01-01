package beego_locks

import (
	"context"
	"fmt"
	"database/sql"
	"github.com/beego/beego/orm"
	"github.com/storage-lock/go-storage"
)

// BeegoOrmConnectionManager 用来复用beego orm（https://github.com/beego/beego）的连接
//
// 单测见 beego_coverage_test.go（构造函数/Take/Return/Shutdown 与端到端加解锁）。
type BeegoOrmConnectionManager struct {
	db *orm.DB
}

var _ storage.ConnectionManager[*sql.DB] = &BeegoOrmConnectionManager{}

func NewBeegoConnectionManager(db *orm.DB) *BeegoOrmConnectionManager {
	return &BeegoOrmConnectionManager{
		db: db,
	}
}

func (x *BeegoOrmConnectionManager) Name() string {
	return "beego-orm-connection-manager"
}

func (x *BeegoOrmConnectionManager) Take(ctx context.Context) (*sql.DB, error) {
	// nil 守卫：nil orm.DB / nil DB 字段都会交回 nil *sql.DB，上层直接段错误。
	if x.db == nil || x.db.DB == nil {
		return nil, fmt.Errorf("beego connection manager: orm.DB or its underlying *sql.DB is nil")
	}
	return x.db.DB, nil
}

func (x *BeegoOrmConnectionManager) Return(ctx context.Context, db *sql.DB) error {
	return nil
}

// Shutdown 不关闭 beego orm 的连接池：orm.DB 归调用方（应用）所有，连接管理器只是借用者。
// 与 gorm/xorm/sqlx 三个连接管理器保持同一语义：借用不释放（理由同上）。
func (x *BeegoOrmConnectionManager) Shutdown(ctx context.Context) error {
	return nil
}
