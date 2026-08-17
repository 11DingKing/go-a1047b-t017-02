package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/arcticfreight/dispatch/internal/domain/container"
)

func newMonitoredBatch(t *testing.T, svc *MonitoringService, batchID, bookingID string) {
	t.Helper()
	batch, err := container.NewBatch(batchID, bookingID, "VM1",
		container.CargoTypeBattery, 5, 0, 10)
	if err != nil {
		t.Fatalf("new batch: %v", err)
	}
	if err := svc.CreateBatch(context.Background(), batch); err != nil {
		t.Fatalf("create batch: %v", err)
	}
}

// Callers decide whether to raise a cold-chain alarm by matching the sentinel
// error, not by comparing message text, so a breach must stay identifiable
// through the returned error chain.
func TestRecordReadingBreachIsIdentifiableAsThresholdBreach(t *testing.T) {
	st := newTestStore()
	svc := NewMonitoringService(st)
	ctx := context.Background()
	newMonitoredBatch(t, svc, "MB-1", "B-MB-1")

	err := svc.RecordReading(ctx, "MB-1", 99, time.Now())
	if err == nil {
		t.Fatal("recording a breaching reading must report an error")
	}
	if !errors.Is(err, container.ErrThresholdBreached) {
		t.Fatalf("breach must be identifiable as container.ErrThresholdBreached, got %v", err)
	}

	batch, gerr := svc.GetBatch(ctx, "MB-1")
	if gerr != nil {
		t.Fatalf("get batch: %v", gerr)
	}
	if !batch.IsFrozen() {
		t.Fatal("batch should be frozen after a breach")
	}
}

// Once a batch is frozen every further reading must be refused with the frozen
// sentinel so callers can distinguish "already frozen" from a fresh breach.
func TestRecordReadingOnFrozenBatchIsIdentifiableAsFrozen(t *testing.T) {
	st := newTestStore()
	svc := NewMonitoringService(st)
	ctx := context.Background()
	newMonitoredBatch(t, svc, "MB-2", "B-MB-2")

	if err := svc.RecordReading(ctx, "MB-2", 99, time.Now()); err == nil {
		t.Fatal("first breaching reading must report an error")
	}

	err := svc.RecordReading(ctx, "MB-2", 5, time.Now())
	if !errors.Is(err, container.ErrContainerFrozen) {
		t.Fatalf("reading on a frozen batch must be identifiable as container.ErrContainerFrozen, got %v", err)
	}
}

// In-range readings stay silent.
func TestRecordReadingInRangeReportsNoError(t *testing.T) {
	st := newTestStore()
	svc := NewMonitoringService(st)
	ctx := context.Background()
	newMonitoredBatch(t, svc, "MB-3", "B-MB-3")

	if err := svc.RecordReading(ctx, "MB-3", 5, time.Now()); err != nil {
		t.Fatalf("in-range reading must not report an error, got %v", err)
	}
	batch, err := svc.GetBatch(ctx, "MB-3")
	if err != nil {
		t.Fatalf("get batch: %v", err)
	}
	if batch.IsFrozen() {
		t.Fatal("batch must not be frozen after an in-range reading")
	}
}

// An unknown batch id keeps reporting the store's not-found error.
func TestRecordReadingOnUnknownBatchReportsNotFound(t *testing.T) {
	st := newTestStore()
	svc := NewMonitoringService(st)

	err := svc.RecordReading(context.Background(), "MB-MISSING", 5, time.Now())
	if err == nil {
		t.Fatal("unknown batch must report an error")
	}
	if errors.Is(err, container.ErrThresholdBreached) || errors.Is(err, container.ErrContainerFrozen) {
		t.Fatalf("unknown batch must not look like a monitoring alarm, got %v", err)
	}
}
