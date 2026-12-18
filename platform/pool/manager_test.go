package pool

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPoolStatsRecordAndGet(t *testing.T) {
	var s PoolStats
	s.RecordAcquire(100 * time.Nanosecond)
	s.RecordAcquire(300 * time.Nanosecond)
	s.RecordEmptyAcquire()
	s.RecordCanceledAcquire()
	s.RecordQuery(200*time.Nanosecond, nil)
	s.RecordQuery(100*time.Nanosecond, errors.New("qfail"))

	acq, idle, total, max, empty, canceled, avgAcq, avgQ, qc, qe := s.Get()
	assert.Equal(t, int32(2), acq)
	assert.Equal(t, int32(0), idle)
	assert.Equal(t, int32(0), total)
	assert.Equal(t, int32(0), max)
	assert.Equal(t, int64(1), empty)
	assert.Equal(t, int64(1), canceled)
	assert.Equal(t, int64(200), avgAcq) // (100+300)/2
	assert.Equal(t, int64(150), avgQ)
	assert.Equal(t, int64(2), qc)
	assert.Equal(t, int64(1), qe)
}

func TestPoolStatsGetZeroValues(t *testing.T) {
	var s PoolStats
	acq, _, _, _, empty, canceled, avgAcq, avgQ, qc, qe := s.Get()
	assert.Zero(t, acq)
	assert.Zero(t, empty)
	assert.Zero(t, canceled)
	assert.Zero(t, avgAcq)
	assert.Zero(t, avgQ)
	assert.Zero(t, qc)
	assert.Zero(t, qe)
}

func TestNewAutoScalerDefaults(t *testing.T) {
	pm := &PoolManager{}
	as := NewAutoScaler(pm, 0, 0, 0, 100, 5)
	assert.Equal(t, 30*time.Second, as.interval)
	assert.Equal(t, 0.7, as.upThresh)
	assert.Equal(t, 0.3, as.downThresh)
	assert.Equal(t, int32(100), as.maxSize)
	assert.Equal(t, int32(5), as.minSize)

	as2 := NewAutoScaler(pm, 5*time.Second, 0.9, 0.2, 50, 1)
	assert.Equal(t, 5*time.Second, as2.interval)
	assert.Equal(t, 0.9, as2.upThresh)
	assert.Equal(t, 0.2, as2.downThresh)
}

func TestAutoScalerResizeIsNoop(t *testing.T) {
	as := NewAutoScaler(&PoolManager{}, time.Second, 0.7, 0.3, 10, 1)
	assert.NotPanics(t, func() { as.resize(5) })
}

func TestAutoScalerRunExitsOnContextCancel(t *testing.T) {
	as := NewAutoScaler(&PoolManager{}, time.Hour, 0.7, 0.3, 10, 1)
	ctx, cancel := context.WithCancel(context.Background())
	as.Start(ctx)
	cancel()
	done := make(chan struct{})
	go func() { as.wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("autoscaler run did not exit on ctx cancel")
	}
}

func TestAutoScalerStopSetsClosed(t *testing.T) {
	// NOTE: Stop waits on wg; with a long ticker interval and no pool,
	// run only observes closed on next tick or ctx cancel. Use cancel path
	// coverage above; here just verify closed flag via a ctx-cancelled scaler
	// where wg is already done.
	as := NewAutoScaler(&PoolManager{}, time.Hour, 0.7, 0.3, 10, 1)
	ctx, cancel := context.WithCancel(context.Background())
	as.Start(ctx)
	cancel()
	as.wg.Wait()
	as.Stop()
	assert.True(t, as.closed.Load())
}

func TestErrorRow(t *testing.T) {
	want := errors.New("acquire failed")
	r := &errorRow{err: want}
	var s string
	assert.ErrorIs(t, r.Scan(&s), want)
	assert.ErrorIs(t, r.ScanStruct(&s), want)
	assert.ErrorIs(t, r.Scan(), want)
}

func TestObjectPoolBuffers(t *testing.T) {
	buf := GetBytesBuffer()
	require.NotNil(t, buf)
	buf.WriteString("junk")
	PutBytesBuffer(buf)
	buf2 := GetBytesBuffer()
	assert.Equal(t, "", buf2.String(), "buffer reset on Get")
	assert.NotPanics(t, func() { PutBytesBuffer(buf2) })

	sb := GetStringBuilder()
	require.NotNil(t, sb)
	sb.WriteString("junk")
	PutStringBuilder(sb)
	sb2 := GetStringBuilder()
	assert.Equal(t, "", sb2.String())
	assert.NotPanics(t, func() { PutStringBuilder(sb2) })
}

func TestGetJSONEncoder(t *testing.T) {
	enc := GetJSONEncoder()
	require.NotNil(t, enc)
	// Encoder writes to pooled buffer internally; just ensure Encode works.
	assert.NotPanics(t, func() { _ = enc.Encode(map[string]int{"a": 1}) })
}

func TestClaimsPoolInternal(t *testing.T) {
	c := claimsPool.Get()
	assert.NotNil(t, c)
	claimsPool.Put(c)
}
