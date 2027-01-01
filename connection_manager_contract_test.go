package beego_locks

import (
	"context"
	"testing"

	"github.com/beego/beego/orm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBeegoConnectionManager_SharePoolContract(t *testing.T) {
	ormDB := testBeegoDB(t)
	cm := NewBeegoConnectionManager(ormDB)
	ctx := context.Background()

	first, err := cm.Take(ctx)
	require.NoError(t, err)
	require.NotNil(t, first)
	second, err := cm.Take(ctx)
	require.NoError(t, err)
	assert.Same(t, first, second, "Take 必须返回同一个共享池句柄")

	require.NoError(t, cm.Return(ctx, first))
	require.NoError(t, first.PingContext(ctx))
	require.NoError(t, cm.Shutdown(ctx))
	require.NoError(t, first.PingContext(ctx))
}

// nil orm.DB 与"orm.DB 里 DB 字段为 nil"都必须报错，不能交回 nil 句柄。
func TestBeegoConnectionManager_NilDB(t *testing.T) {
	for name, db := range map[string]*orm.DB{
		"nil-orm-db":         nil,
		"orm-db-without-db":  {},
	} {
		t.Run(name, func(t *testing.T) {
			cm := NewBeegoConnectionManager(db)
			got, err := cm.Take(context.Background())
			require.Error(t, err)
			assert.Nil(t, got)
		})
	}
}
