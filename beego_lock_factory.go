package beego_locks

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/beego/beego/orm"
	sqldb_storage "github.com/storage-lock/go-sqldb-storage"
	"github.com/storage-lock/go-storage"
	storage_lock_factory "github.com/storage-lock/go-storage-lock-factory"
)

type BeegoLockFactory struct {
	db *orm.DB
	*storage_lock_factory.StorageLockFactory[*sql.DB]
}

func NewBeegoLockFactory(db *orm.DB) (*BeegoLockFactory, error) {
	return NewBeegoLockFactoryWithOptions(context.Background(), db, nil)
}

// NewBeegoLockFactoryWithOptions 与 NewBeegoLockFactory 相同，额外透传底层 Storage 的可选参数。
//
// T4 底座审查：本包装结构体只有 *orm.DB，没有地方放 TimeProvider，于是经由
// sqldb_storage 建出来的 Storage 只能用数据库服务端时钟。需要换 NTP
// （多机/容器时钟漂移）或想统一时间口径时用本入口。
// storageOptions 可为 nil（等价于 NewBeegoLockFactory）。
func NewBeegoLockFactoryWithOptions(ctx context.Context, db *orm.DB, storageOptions *sqldb_storage.SqlDbStorageOptions) (*BeegoLockFactory, error) {
	if db == nil {
		return nil, fmt.Errorf("db can not nil")
	}

	connectionManager := NewBeegoConnectionManager(db)

	s, err := CreateStorageForBeegoWithOptions(ctx, db, connectionManager, storageOptions)
	if err != nil {
		return nil, err
	}

	factory := storage_lock_factory.NewStorageLockFactory[*sql.DB](s, connectionManager)

	return &BeegoLockFactory{
		db:                 db,
		StorageLockFactory: factory,
	}, nil
}

// CreateStorageForBeego 尝试从beego orm创建Storage
func CreateStorageForBeego(db *orm.DB, connectionManager storage.ConnectionManager[*sql.DB]) (storage.Storage, error) {
	return CreateStorageForBeegoWithOptions(context.Background(), db, connectionManager, nil)
}

// CreateStorageForBeegoWithOptions 同 CreateStorageForBeego，可透传 Storage 可选参数（TimeProvider 等）。
func CreateStorageForBeegoWithOptions(ctx context.Context, db *orm.DB, connectionManager storage.ConnectionManager[*sql.DB], storageOptions *sqldb_storage.SqlDbStorageOptions) (storage.Storage, error) {
	// 导出入口：调用方可能直接传 nil（本函数会用 db.Name()/db.DB 等字段，nil 时 panic）
	if db == nil {
		return nil, fmt.Errorf("db can not nil")
	}
	return sqldb_storage.NewStorageBySqlDbWithOptions(ctx, db.DB, connectionManager, storageOptions)
}
