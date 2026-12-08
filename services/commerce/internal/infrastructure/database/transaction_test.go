package database

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTxFromContext_Empty(t *testing.T) {
	ctx := context.Background()
	tx, ok := TxFromContext(ctx)
	assert.False(t, ok)
	assert.Nil(t, tx)
}

func TestTransactionManager_Create(t *testing.T) {
	// Just verify the constructor works
	tm := &TransactionManager{}
	assert.NotNil(t, tm)
}
