package service

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
	"uuid"

	"github.com/liaradb/liaradb/access/heap"
	"github.com/liaradb/liaradb/application/collection/eventlog"
	"github.com/liaradb/liaradb/application/collection/idempotency"
	"github.com/liaradb/liaradb/application/collection/indexed"
	"github.com/liaradb/liaradb/application/collection/keyvalue"
	"github.com/liaradb/liaradb/application/collection/outbox"
	"github.com/liaradb/liaradb/application/collection/tenant"
	"github.com/liaradb/liaradb/application/domain/command"
	"github.com/liaradb/liaradb/application/domain/entity"
	"github.com/liaradb/liaradb/application/domain/globalversion"
	"github.com/liaradb/liaradb/application/domain/query"
	"github.com/liaradb/liaradb/application/domain/value"
	"github.com/liaradb/liaradb/storage/buffer"
	"github.com/liaradb/liaradb/storage/filecache"
	"github.com/liaradb/liaradb/storage/link"
	"github.com/liaradb/liaradb/storage/page"
	"github.com/liaradb/liaradb/storage/transaction"
	"github.com/liaradb/liaradb/storage/transaction/log"
	"github.com/liaradb/liaradb/util/testing/filetesting"
	"github.com/liaradb/liaradb/util/testing/should"
	"github.com/liaradb/liaradb/util/testing/storagetesting"
)

func TestEventService_InitGlobalVersions(t *testing.T) {
	t.Parallel()

	t.Run("should handle default", should.Sync(func(t *testing.T) {
		fsys, dir := createFiles()
		m, _ := createManagerFromFileSystem(t, 1024, 1024, fsys, dir)
		ic := indexed.New(heap.New())
		tc := tenant.New(ic)

		es := NewEventService(m,
			tc,
			idempotency.New(ic),
			eventlog.New(ic),
			keyvalue.New(ic),
			outbox.New(ic))

		if err := es.InitGlobalVersions(t.Context(), fsys, dir); err != nil {
			t.Fatal(err)
		}
	}))

	t.Run("should return error on canceled contexts", should.Sync(func(t *testing.T) {
		fsys, dir := createFiles()
		m, _ := createManagerFromFileSystem(t, 1024, 1024, fsys, dir)
		ic := indexed.New(heap.New())
		tc := tenant.New(ic)

		es := NewEventService(m,
			tc,
			idempotency.New(ic),
			eventlog.New(ic),
			keyvalue.New(ic),
			outbox.New(ic))

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		if err := es.InitGlobalVersions(ctx, fsys, dir); err == nil {
			t.Fatal("should return error")
		}
	}))

	t.Run("should return error on file error", should.Sync(func(t *testing.T) {
		fsys, dir := createFiles()
		m, _ := createManagerFromFileSystem(t, 1024, 1024, fsys, dir)
		ic := indexed.New(heap.New())
		tc := tenant.New(ic)

		es := NewEventService(m,
			tc,
			idempotency.New(ic),
			eventlog.New(ic),
			keyvalue.New(ic),
			outbox.New(ic))

		fs := fsys.(*filecache.Cache).FSYS().(*filetesting.FileSystem)
		fs.SetFail(true)

		if err := es.InitGlobalVersions(t.Context(), fsys, dir); err == nil {
			t.Fatal("should return error")
		}
	}))

	t.Run("should init global versions", should.Sync(func(t *testing.T) {
		fsys, dir := createFiles()

		aggregateName := value.NewAggregateName("aggregate")
		eventName := value.NewEventName("event")
		aggregateID := value.NewAggregateID("abcd")

		{
			m, _ := createManagerFromFileSystem(t, 1024, 1024, fsys, dir)
			ic := indexed.New(heap.New())
			tc := tenant.New(ic)

			ts := NewTenantService(m, tc)
			tid0, err := ts.Create(t.Context(), command.CreateTenant{
				TenantName: value.NewTenantName("tenant 0"),
			})
			if err != nil {
				t.Fatal(err)
			}

			es := NewEventService(m,
				tc,
				idempotency.New(ic),
				eventlog.New(ic),
				keyvalue.New(ic),
				outbox.New(ic))

			if err := es.Append(t.Context(), command.AppendEvent{
				TenantID: tid0,
				Events: []command.EventOptions{{
					AggregateName: aggregateName,
					AggregateID:   aggregateID,
					Name:          eventName,
					Version:       value.NewVersion(1),
				}},
			}); err != nil {
				t.Fatal(err)
			}

			m.Shutdown(t.Context(), time.Now())
		}

		{
			m, _ := createManagerFromFileSystem(t, 1024, 1024, fsys, dir)
			ic := indexed.New(heap.New())
			tc := tenant.New(ic)

			ts := NewTenantService(m, tc)
			tid0, err := ts.Create(t.Context(), command.CreateTenant{
				TenantName: value.NewTenantName("tenant 0"),
			})
			if err != nil {
				t.Fatal(err)
			}

			es := NewEventService(m,
				tc,
				idempotency.New(ic),
				eventlog.New(ic),
				keyvalue.New(ic),
				outbox.New(ic))

			if err := es.InitGlobalVersions(t.Context(), fsys, dir); err != nil {
				t.Fatal(err)
			}

			if err := es.Append(t.Context(), command.AppendEvent{
				TenantID: tid0,
				Events: []command.EventOptions{{
					AggregateName: value.NewAggregateName("aggregate"),
					AggregateID:   aggregateID,
					Name:          value.NewEventName("event"),
					Version:       value.NewVersion(2),
				}},
			}); err != nil {
				t.Fatal(err)
			}

			c := 1
			for e, err := range es.Get(t.Context(), tid0, value.NewPartitionID(0), aggregateID) {
				if err != nil {
					t.Fatal(err)
				}

				if gv, want := e.GlobalVersion(), globalversion.New(uint64(c)); gv != want {
					t.Errorf("incorrect global version: %v, expected: %v", gv, want)
				}

				c++
			}
		}
	}))
}

func TestEventService_Append(t *testing.T) {
	t.Parallel()

	t.Run("should append", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		ts := tenant.New(ic)
		es := NewEventService(m,
			ts,
			idempotency.New(ic),
			eventlog.New(ic),
			keyvalue.New(ic),
			outbox.New(ic))

		tid := initTenant(t, m, ts)
		aggregateName := value.NewAggregateName("example")
		aggregateID := value.NewAggregateID(uuid.NewV7().String())

		eos := []command.EventOptions{{
			// ID:         value.NewEventID(),
			AggregateName: aggregateName,
			AggregateID:   aggregateID,
			Version:       value.NewVersion(1),
		}, {
			// ID:         value.NewEventID(),
			AggregateName: aggregateName,
			AggregateID:   aggregateID,
			Version:       value.NewVersion(2),
		}, {
			// ID:         value.NewEventID(),
			AggregateName: aggregateName,
			AggregateID:   aggregateID,
			Version:       value.NewVersion(3),
		}}

		if err := es.Append(t.Context(), command.AppendEvent{
			TenantID: tid,
			Events:   eos[0:1],
		}); err != nil {
			t.Fatal(err)
		}

		if err := es.Append(t.Context(), command.AppendEvent{
			TenantID: tid,
			Events:   eos[1:2],
		}); err != nil {
			t.Fatal(err)
		}

		if err := es.Append(t.Context(), command.AppendEvent{
			TenantID: tid,
			Events:   eos[2:3],
		}); err != nil {
			t.Fatal(err)
		}

		c := 0
		for e, err := range es.Get(t.Context(), tid, value.NewPartitionID(0), aggregateID) {
			if err != nil {
				t.Fatal(err)
			}

			eo := eos[c]

			if aggregateID, want := e.AggregateID(), eo.AggregateID; aggregateID != want {
				t.Errorf("incorrect aggregate id: %v, expected: %v", aggregateID, want)
			}
			if aggregateName, want := e.AggregateName(), eo.AggregateName; aggregateName != want {
				t.Errorf("incorrect aggregate name: %v, expected: %v", aggregateName, want)
			}
			if v, want := e.Version(), eo.Version; v != want {
				t.Errorf("incorrect version: %v, expected: %v", v, want)
			}

			c++
		}

		for range es.Get(t.Context(), tid, value.NewPartitionID(0), aggregateID) {
			break
		}
	}))

	t.Run("should append using default tenant id", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		ts := tenant.New(ic)
		es := NewEventService(m,
			ts,
			idempotency.New(ic),
			eventlog.New(ic),
			keyvalue.New(ic),
			outbox.New(ic))

		tid := initTenant(t, m, ts)
		aggregateName := value.NewAggregateName("example")
		aggregateID := value.NewAggregateID(uuid.NewV7().String())

		eos := []command.EventOptions{{
			// ID:         value.NewEventID(),
			AggregateName: aggregateName,
			AggregateID:   aggregateID,
			Version:       value.NewVersion(1),
		}, {
			// ID:         value.NewEventID(),
			AggregateName: aggregateName,
			AggregateID:   aggregateID,
			Version:       value.NewVersion(2),
		}, {
			// ID:         value.NewEventID(),
			AggregateName: aggregateName,
			AggregateID:   aggregateID,
			Version:       value.NewVersion(3),
		}}

		if err := es.Append(t.Context(), command.AppendEvent{
			Events: eos[0:1],
		}); err != nil {
			t.Fatal(err)
		}

		if err := es.Append(t.Context(), command.AppendEvent{
			Events: eos[1:2],
		}); err != nil {
			t.Fatal(err)
		}

		if err := es.Append(t.Context(), command.AppendEvent{
			Events: eos[2:3],
		}); err != nil {
			t.Fatal(err)
		}

		c := 0
		for e, err := range es.Get(t.Context(), value.DefaultTenantID, value.NewPartitionID(0), aggregateID) {
			if err != nil {
				t.Fatal(err)
			}

			eo := eos[c]

			if aggregateID, want := e.AggregateID(), eo.AggregateID; aggregateID != want {
				t.Errorf("incorrect aggregate id: %v, expected: %v", aggregateID, want)
			}
			if aggregateName, want := e.AggregateName(), eo.AggregateName; aggregateName != want {
				t.Errorf("incorrect aggregate name: %v, expected: %v", aggregateName, want)
			}
			if v, want := e.Version(), eo.Version; v != want {
				t.Errorf("incorrect version: %v, expected: %v", v, want)
			}

			c++
		}

		for range es.Get(t.Context(), tid, value.NewPartitionID(0), aggregateID) {
			break
		}

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		c = 0
		for _, err := range es.Get(ctx, value.DefaultTenantID, value.NewPartitionID(0), aggregateID) {
			if err == nil {
				t.Fatal("should return error")
			}
			c++
		}
		if c != 1 {
			t.Errorf("incorrect count: %v, expected: %v", c, 1)
		}
	}))

	t.Run("should not append using unknown tenant id", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		ts := tenant.New(ic)
		es := NewEventService(m,
			ts,
			idempotency.New(ic),
			eventlog.New(ic),
			keyvalue.New(ic),
			outbox.New(ic))

		aggregateName := value.NewAggregateName("example")
		aggregateID := value.NewAggregateID(uuid.NewV7().String())

		if err := es.Append(t.Context(), command.AppendEvent{
			TenantID: value.NewTenantID(),
			Events: []command.EventOptions{{
				// ID:         value.NewEventID(),
				AggregateName: aggregateName,
				AggregateID:   aggregateID,
				Version:       value.NewVersion(1),
			}},
		}); err == nil {
			t.Fatal("should return error")
		}
	}))

	t.Run("should not append existing versions", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		ts := tenant.New(ic)
		es := NewEventService(m,
			ts,
			idempotency.New(ic),
			eventlog.New(ic),
			keyvalue.New(ic),
			outbox.New(ic))

		tid := initTenant(t, m, ts)
		aggregateName := value.NewAggregateName("example")
		aggregateID := value.NewAggregateID(uuid.NewV7().String())

		eos := []command.EventOptions{{
			// ID:         value.NewEventID(),
			AggregateName: aggregateName,
			AggregateID:   aggregateID,
			Version:       value.NewVersion(1),
		}}

		if err := es.Append(t.Context(), command.AppendEvent{
			TenantID: tid,
			Events:   eos[0:1],
		}); err != nil {
			t.Fatal(err)
		}

		if err := es.Append(t.Context(), command.AppendEvent{
			TenantID: tid,
			Events:   eos[0:1],
		}); err == nil {
			t.Fatal("should return error")
		}
	}))

	t.Run("should not append existing versions in same transaction", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		ts := tenant.New(ic)
		es := NewEventService(m,
			ts,
			idempotency.New(ic),
			eventlog.New(ic),
			keyvalue.New(ic),
			outbox.New(ic))

		tid := initTenant(t, m, ts)
		aggregateName := value.NewAggregateName("example")
		aggregateID := value.NewAggregateID(uuid.NewV7().String())

		if err := es.Append(t.Context(), command.AppendEvent{
			TenantID: tid,
			Events: []command.EventOptions{{
				// ID:         value.NewEventID(),
				AggregateName: aggregateName,
				AggregateID:   aggregateID,
				Version:       value.NewVersion(1),
			}, {
				// ID:         value.NewEventID(),
				AggregateName: aggregateName,
				AggregateID:   aggregateID,
				Version:       value.NewVersion(1),
			}},
		}); err == nil {
			t.Fatal("should return error")
		}
	}))

	t.Run("should skip append if request id is present", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		ts := tenant.New(ic)
		es := NewEventService(m,
			ts,
			idempotency.New(ic),
			eventlog.New(ic),
			keyvalue.New(ic),
			outbox.New(ic))

		tid := initTenant(t, m, ts)
		aggregateName := value.NewAggregateName("example")
		aggregateID := value.NewAggregateID(uuid.NewV7().String())
		rqid := value.NewRequestID()

		eos := []command.EventOptions{{
			// ID:         value.NewEventID(),
			AggregateName: aggregateName,
			AggregateID:   aggregateID,
			Version:       value.NewVersion(1),
		}}

		if err := es.Append(t.Context(), command.AppendEvent{
			TenantID:  tid,
			RequestID: &rqid,
			Events:    eos[0:1],
		}); err != nil {
			t.Fatal(err)
		}

		if err := es.Append(t.Context(), command.AppendEvent{
			TenantID:  tid,
			RequestID: &rqid,
			Events:    eos[0:1],
		}); err != nil {
			t.Fatal(err)
		}
	}))

	t.Run("should not append if context is canceled", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		ts := tenant.New(ic)
		es := NewEventService(m,
			ts,
			idempotency.New(ic),
			eventlog.New(ic),
			keyvalue.New(ic),
			outbox.New(ic))

		tid := initTenant(t, m, ts)
		aggregateName := value.NewAggregateName("example")
		aggregateID := value.NewAggregateID(uuid.NewV7().String())

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		if err := es.Append(ctx, command.AppendEvent{
			TenantID: tid,
			Events: []command.EventOptions{{
				// ID:         value.NewEventID(),
				AggregateName: aggregateName,
				AggregateID:   aggregateID,
				Version:       value.NewVersion(1),
			}},
		}); err == nil {
			t.Fatal("should return error")
		}
	}))

	t.Run("should not append if context is canceled", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		ts := tenant.New(ic)
		es := NewEventService(m,
			ts,
			idempotency.New(ic),
			eventlog.New(ic),
			keyvalue.New(ic),
			outbox.New(ic))

		tid := initTenant(t, m, ts)

		if err := es.Append(t.Context(), command.AppendEvent{
			TenantID: tid,
		}); err == nil {
			t.Fatal("should return error")
		}
	}))

	t.Run("should append large", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		ts := tenant.New(ic)

		es := NewEventService(m,
			ts,
			idempotency.New(ic),
			eventlog.New(ic),
			keyvalue.New(ic),
			outbox.New(ic))

		tid := initTenant(t, m, ts)
		aggregateID := value.NewAggregateID(uuid.NewV7().String())
		if err := es.Append(t.Context(), command.AppendEvent{
			TenantID: tid,
			Events: []command.EventOptions{{
				// ID:         value.NewEventID(),
				AggregateName: value.NewAggregateName("example"),
				AggregateID:   aggregateID,
				Version:       value.NewVersion(1),
			}},
		}); err != nil {
			t.Fatal(err)
		}

		if err := es.Append(t.Context(), command.AppendEvent{
			TenantID: tid,
			Events: []command.EventOptions{{
				// ID:         value.NewEventID(),
				AggregateName: value.NewAggregateName("example"),
				AggregateID:   aggregateID,
				Version:       value.NewVersion(2),
			}},
		}); err != nil {
			t.Fatal(err)
		}

		if err := es.Append(t.Context(), command.AppendEvent{
			TenantID: tid,
			Events: []command.EventOptions{{
				// ID:         value.NewEventID(),
				AggregateName: value.NewAggregateName("example"),
				AggregateID:   aggregateID,
				Version:       value.NewVersion(3),
			}},
		}); err != nil {
			t.Fatal(err)
		}

		synctest.Wait()
	}))

	t.Run("should return error on invalid version", should.Sync(func(t *testing.T) {
		es := NewEventService(nil, nil, nil, nil, nil, nil)

		aggregateID := value.NewAggregateID(uuid.NewV7().String())
		want := command.EventOptions{
			// ID:         value.NewEventID(),
			AggregateName: value.NewAggregateName("example"),
			AggregateID:   aggregateID,
			Version:       value.NewVersion(0),
		}

		if err := es.Append(t.Context(), command.AppendEvent{
			TenantID: value.NewTenantID(),
			Events:   []command.EventOptions{want}},
		); !errors.Is(err, value.ErrAggregateVersionInvalid) {
			t.Error("should return error")
		}

		synctest.Wait()
	}))
}

func TestEventService_GetByAggregateIDAndName(t *testing.T) {
	t.Parallel()
	t.Skip()

	t.Run("should filter by aggregate id and name", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		ts := tenant.New(ic)
		es := NewEventService(m,
			ts,
			idempotency.New(ic),
			eventlog.New(ic),
			keyvalue.New(ic),
			outbox.New(ic))

		tid := initTenant(t, m, ts)
		aggregateName0 := value.NewAggregateName("example0")
		aggregateName1 := value.NewAggregateName("example1")
		aggregateID := value.NewAggregateID(uuid.NewV7().String())

		eos := []command.EventOptions{{
			// ID:         value.NewEventID(),
			AggregateName: aggregateName0,
			AggregateID:   aggregateID,
			Version:       value.NewVersion(1),
		}, {
			// ID:         value.NewEventID(),
			AggregateName: aggregateName1,
			AggregateID:   aggregateID,
			Version:       value.NewVersion(1),
		}, {
			// ID:         value.NewEventID(),
			AggregateName: aggregateName0,
			AggregateID:   aggregateID,
			Version:       value.NewVersion(2),
		}, {
			// ID:         value.NewEventID(),
			AggregateName: aggregateName1,
			AggregateID:   aggregateID,
			Version:       value.NewVersion(2),
		}, {
			// ID:         value.NewEventID(),
			AggregateName: aggregateName0,
			AggregateID:   aggregateID,
			Version:       value.NewVersion(3),
		}, {
			// ID:         value.NewEventID(),
			AggregateName: aggregateName1,
			AggregateID:   aggregateID,
			Version:       value.NewVersion(3),
		}}

		if err := es.Append(t.Context(), command.AppendEvent{
			TenantID: tid,
			Events:   eos,
		}); err != nil {
			t.Fatal(err)
		}

		c := 0
		for e, err := range es.GetByAggregateIDAndName(t.Context(), tid, value.NewPartitionID(0), aggregateID, aggregateName1) {
			if err != nil {
				t.Fatal(err)
			}

			eo := eos[2*c]

			if aggregateID, want := e.AggregateID(), eo.AggregateID; aggregateID != want {
				t.Errorf("incorrect aggregate id: %v, expected: %v", aggregateID, want)
			}
			if aggregateName, want := e.AggregateName(), eo.AggregateName; aggregateName != want {
				t.Errorf("incorrect aggregate name: %v, expected: %v", aggregateName, want)
			}
			if v, want := e.Version(), eo.Version; v != want {
				t.Errorf("incorrect version: %v, expected: %v", v, want)
			}

			c++
		}

		for range es.Get(t.Context(), tid, value.NewPartitionID(0), aggregateID) {
			break
		}
	}))
}

func TestEventService_TestIdempotency(t *testing.T) {
	t.Parallel()

	t.Run("should return true if not present", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		ts := tenant.New(ic)
		es := NewEventService(m,
			ts,
			idempotency.New(ic),
			eventlog.New(ic),
			keyvalue.New(ic),
			outbox.New(ic))

		tid := initTenant(t, m, ts)
		rqid := value.NewRequestID()

		if ok, err := es.TestIdempotency(t.Context(), query.TestIdempotency{
			TenantID:  tid,
			RequestID: rqid,
		}); err != nil {
			t.Fatal(err)
		} else if !ok {
			t.Error("should return true")
		}
	}))

	t.Run("should return false if not present", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		ts := tenant.New(ic)
		es := NewEventService(m,
			ts,
			idempotency.New(ic),
			eventlog.New(ic),
			keyvalue.New(ic),
			outbox.New(ic))

		tid := initTenant(t, m, ts)
		aggregateName := value.NewAggregateName("example")
		aggregateID := value.NewAggregateID(uuid.NewV7().String())
		rqid := value.NewRequestID()

		eos := []command.EventOptions{{
			// ID:         value.NewEventID(),
			AggregateName: aggregateName,
			AggregateID:   aggregateID,
			Version:       value.NewVersion(1),
		}}

		if err := es.Append(t.Context(), command.AppendEvent{
			TenantID:  tid,
			RequestID: &rqid,
			Events:    eos[0:1],
		}); err != nil {
			t.Fatal(err)
		}

		if ok, err := es.TestIdempotency(t.Context(), query.TestIdempotency{
			TenantID:  tid,
			RequestID: rqid,
		}); err != nil {
			t.Fatal(err)
		} else if ok {
			t.Error("should return false")
		}
	}))

	t.Run("should return error if context is canceled", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		ts := tenant.New(ic)
		es := NewEventService(m,
			ts,
			idempotency.New(ic),
			eventlog.New(ic),
			keyvalue.New(ic),
			outbox.New(ic))

		tid := initTenant(t, m, ts)
		rqid := value.NewRequestID()

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		if ok, err := es.TestIdempotency(ctx, query.TestIdempotency{
			TenantID:  tid,
			RequestID: rqid,
		}); err == nil {
			t.Fatal("should return error")
		} else if ok {
			t.Error("should return false")
		}
	}))
}

func TestEventService_GetAfterGlobalVersion(t *testing.T) {
	t.Parallel()

	aggregateName := value.NewAggregateName("example")
	aggregateID := value.NewAggregateID(uuid.NewV7().String())

	eos := []command.EventOptions{{
		AggregateName: aggregateName,
		AggregateID:   aggregateID,
		Version:       value.NewVersion(1),
	}, {
		AggregateName: aggregateName,
		AggregateID:   aggregateID,
		Version:       value.NewVersion(2),
	}, {
		AggregateName: aggregateName,
		AggregateID:   aggregateID,
		Version:       value.NewVersion(3),
	}}

	t.Run("should noop if limit is <= 0", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		idp := idempotency.New(ic)
		ob := outbox.New(ic)
		tn := tenant.New(ic)
		es := NewEventService(m,
			tn,
			idp,
			eventlog.New(ic),
			keyvalue.New(ic),
			ob)

		c := 0
		for _, err := range es.GetAfterGlobalVersion(t.Context(),
			value.NewTenantID(),
			globalversion.New(0),
			value.NewSubVersion(0),
			value.NewPartitionID(0),
			0,
		) {
			c++
			if err != nil {
				t.Fatal(err)
			}
		}
		if c != 0 {
			t.Errorf("incorrect count: %v, expected: %v", c, 0)
		}
	}))

	t.Run("should get all events from 0", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		tn := tenant.New(ic)
		es := NewEventService(m,
			tn,
			idempotency.New(ic),
			eventlog.New(ic),
			keyvalue.New(ic),
			outbox.New(ic))

		tid := initTenant(t, m, tn)

		if err := es.Append(t.Context(), command.AppendEvent{
			TenantID: tid,
			Events:   eos,
		}); err != nil {
			t.Fatal(err)
		}

		c := 0
		for e, err := range es.GetAfterGlobalVersion(t.Context(),
			tid,
			globalversion.New(0),
			value.NewSubVersion(0),
			value.NewPartitionID(0),
			100) {
			if err != nil {
				t.Fatal(err)
			}

			eo := eos[c]
			if v, want := e.AggregateID(), eo.AggregateID; v != want {
				t.Errorf("incorrect aggregate id: %v, expected: %v", v, want)
			}
			if v, want := e.Version(), eo.Version; v != want {
				t.Errorf("incorrect version: %v, expected: %v", v, want)
			}

			c++
		}

		if c != len(eos) {
			t.Errorf("incorrect count: %v, expected: %v", c, len(eos))
		}
	}))

	t.Run("should get all events from 2", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		tn := tenant.New(ic)
		es := NewEventService(m,
			tn,
			idempotency.New(ic),
			eventlog.New(ic),
			keyvalue.New(ic),
			outbox.New(ic))

		tid := initTenant(t, m, tn)

		if err := es.Append(t.Context(), command.AppendEvent{
			TenantID: tid,
			Events:   eos,
		}); err != nil {
			t.Fatal(err)
		}

		i := 1
		c := 0
		for e, err := range es.GetAfterGlobalVersion(t.Context(),
			tid,
			globalversion.New(2),
			value.NewSubVersion(0),
			value.NewPartitionID(0),
			100) {
			if err != nil {
				t.Fatal(err)
			}

			eo := eos[i]
			if v, want := e.AggregateID(), eo.AggregateID; v != want {
				t.Errorf("incorrect aggregate id: %v, expected: %v", v, want)
			}
			if v, want := e.Version(), eo.Version; v != want {
				t.Errorf("incorrect version: %v, expected: %v", v, want)
			}

			i++
			c++
		}

		if c != len(eos[1:]) {
			t.Errorf("incorrect count: %v, expected: %v", c, len(eos[1:]))
		}
	}))

	t.Run("should handle canceled contexts", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		tn := tenant.New(ic)
		es := NewEventService(m,
			tn,
			idempotency.New(ic),
			eventlog.New(ic),
			keyvalue.New(ic),
			outbox.New(ic))

		tid := initTenant(t, m, tn)

		if err := es.Append(t.Context(), command.AppendEvent{
			TenantID: tid,
			Events:   eos,
		}); err != nil {
			t.Fatal(err)
		}

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		c := 0
		for _, err := range es.GetAfterGlobalVersion(ctx,
			tid,
			globalversion.New(0),
			value.NewSubVersion(0),
			value.NewPartitionID(0),
			100) {
			c++
			if err == nil {
				t.Fatal("should return error")
			}
		}

		if c != 1 {
			t.Errorf("incorrect count: %v, expected: %v", c, 1)
		}
	}))
}

func TestEventService_GetByOutbox(t *testing.T) {
	t.Parallel()

	aggregateName := value.NewAggregateName("example")
	aggregateID := value.NewAggregateID(uuid.NewV7().String())

	eos := []command.EventOptions{{
		AggregateName: aggregateName,
		AggregateID:   aggregateID,
		Version:       value.NewVersion(1),
	}, {
		AggregateName: aggregateName,
		AggregateID:   aggregateID,
		Version:       value.NewVersion(2),
	}, {
		AggregateName: aggregateName,
		AggregateID:   aggregateID,
		Version:       value.NewVersion(3),
	}}

	t.Run("should noop if limit is <= 0", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		idp := idempotency.New(ic)
		ob := outbox.New(ic)
		tn := tenant.New(ic)
		es := NewEventService(m,
			tn,
			idp,
			eventlog.New(ic),
			keyvalue.New(ic),
			ob)

		c := 0
		for _, err := range es.GetByOutbox(t.Context(), value.NewTenantID(), value.NewOutboxID(), 0) {
			c++
			if err != nil {
				t.Fatal(err)
			}
		}
		if c != 0 {
			t.Errorf("incorrect count: %v, expected: %v", c, 0)
		}
	}))

	t.Run("should get all events from 0", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		idp := idempotency.New(ic)
		ob := outbox.New(ic)
		tn := tenant.New(ic)
		os := NewOutboxService(m,
			tn,
			idp,
			ob)
		es := NewEventService(m,
			tn,
			idp,
			eventlog.New(ic),
			keyvalue.New(ic),
			ob)

		tid := initTenant(t, m, tn)
		oid := initOutbox(t, os, tid)

		if err := es.Append(t.Context(), command.AppendEvent{
			TenantID: tid,
			Events:   eos,
		}); err != nil {
			t.Fatal(err)
		}

		c := 0
		for e, err := range es.GetByOutbox(t.Context(), tid, oid, 100) {
			if err != nil {
				t.Fatal(err)
			}

			eo := eos[c]
			if v, want := e.AggregateID(), eo.AggregateID; v != want {
				t.Errorf("incorrect aggregate id: %v, expected: %v", v, want)
			}
			if v, want := e.Version(), eo.Version; v != want {
				t.Errorf("incorrect version: %v, expected: %v", v, want)
			}

			c++
		}

		if c != len(eos) {
			t.Errorf("incorrect count: %v, expected: %v", c, len(eos))
		}

		for range es.GetByOutbox(t.Context(), tid, oid, 100) {
			break
		}
	}))

	t.Run("should get all events from 2", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		idp := idempotency.New(ic)
		ob := outbox.New(ic)
		tn := tenant.New(ic)
		os := NewOutboxService(m,
			tn,
			idp,
			ob)
		es := NewEventService(m,
			tn,
			idp,
			eventlog.New(ic),
			keyvalue.New(ic),
			ob)

		tid := initTenant(t, m, tn)
		oid := initOutbox(t, os, tid)

		if err := es.Append(t.Context(), command.AppendEvent{
			TenantID: tid,
			Events:   eos,
		}); err != nil {
			t.Fatal(err)
		}

		if err := os.UpdateOutboxPosition(t.Context(), tid, oid,
			globalversion.New(2),
			value.NewSubVersion(0),
		); err != nil {
			t.Fatal(err)
		}

		i := 1
		c := 0
		for e, err := range es.GetByOutbox(t.Context(), tid, oid, 100) {
			if err != nil {
				t.Fatal(err)
			}

			eo := eos[i]
			if v, want := e.AggregateID(), eo.AggregateID; v != want {
				t.Errorf("incorrect aggregate id: %v, expected: %v", v, want)
			}
			if v, want := e.Version(), eo.Version; v != want {
				t.Errorf("incorrect version: %v, expected: %v", v, want)
			}

			i++
			c++
		}

		if c != len(eos[1:]) {
			t.Errorf("incorrect count: %v, expected: %v", c, len(eos[1:]))
		}
	}))

	t.Run("should return error if outbox not found", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		idp := idempotency.New(ic)
		ob := outbox.New(ic)
		tn := tenant.New(ic)
		es := NewEventService(m,
			tn,
			idp,
			eventlog.New(ic),
			keyvalue.New(ic),
			ob)

		tid := initTenant(t, m, tn)

		if err := es.Append(t.Context(), command.AppendEvent{
			TenantID: tid,
			Events:   eos,
		}); err != nil {
			t.Fatal(err)
		}

		c := 0
		for _, err := range es.GetByOutbox(t.Context(), tid, value.NewOutboxID(), 100) {
			c++
			if err == nil {
				t.Fatal("should return error")
			}
		}
		if c != 1 {
			t.Errorf("incorrect count: %v, expected: %v", c, 1)
		}
	}))

	t.Run("should handle canceled contexts", should.Sync(func(t *testing.T) {
		m, _ := createManager(t, 1024, 1024)
		ic := indexed.New(heap.New())
		idp := idempotency.New(ic)
		ob := outbox.New(ic)
		tn := tenant.New(ic)
		os := NewOutboxService(m,
			tn,
			idp,
			ob)
		es := NewEventService(m,
			tn,
			idp,
			eventlog.New(ic),
			keyvalue.New(ic),
			ob)

		tid := initTenant(t, m, tn)
		oid := initOutbox(t, os, tid)

		if err := es.Append(t.Context(), command.AppendEvent{
			TenantID: tid,
			Events:   eos,
		}); err != nil {
			t.Fatal(err)
		}

		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		c := 0
		for _, err := range es.GetByOutbox(ctx, tid, oid, 100) {
			c++
			if err == nil {
				t.Fatal("should return error")
			}
		}
		if c != 1 {
			t.Errorf("incorrect count: %v, expected: %v", c, 1)
		}
	}))
}

func initOutbox(t *testing.T, os *OutboxService, tid value.TenantID) value.OutboxID {
	oid, err := os.CreateOutbox(t.Context(), tid, value.NewPartitionID(0))
	if err != nil {
		t.Fatal(err)
	}

	return oid
}

func initTenant(t *testing.T, m *transaction.Manager, ts *tenant.Tenant) value.TenantID {
	tx, err := m.Next(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	tid := value.NewTenantID()
	if err := tx.Run(t.Context(), func() error {
		return ts.Insert(t.Context(), tx, entity.NewTenant(tid, value.NewTenantName("")))
	}); err != nil {
		t.Fatal(err)
	}
	return tid
}

func createManager(t *testing.T, pageSize int16, maxRecordSize int64) (*transaction.Manager, *buffer.Storage) {
	t.Helper()

	fsys, dir := createFiles()
	return createManagerFromFileSystem(t, pageSize, maxRecordSize, fsys, dir)
}

func createManagerFromFileSystem(
	t *testing.T,
	pageSize int16,
	maxRecordSize int64,
	fsys filecache.FileSystem,
	dir string,
) (*transaction.Manager, *buffer.Storage) {
	t.Helper()

	l := createLog(t, fsys, dir, pageSize, maxRecordSize)
	s := storagetesting.CreateStorageWithFileSystem(t, 256, 1024, fsys, dir)

	m := transaction.NewManager(l, s, 1, func(frid link.FileRecordID, data []byte) *page.Page {
		return page.NewFromSlice(data, 0, 0)
	})
	m.Run(t.Context(), func(err error) {
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Cleanup(func() {
		m.Shutdown(t.Context(), time.Now())
	})

	return m, s
}

func createLog(t *testing.T, fsys filecache.FileSystem, dir string, pageSize int16, maxRecordSize int64) *log.Log {
	t.Helper()

	l := log.New(pageSize, 10, maxRecordSize, 100, fsys, dir)
	if err := l.Run(t.Context(), func(err error) {}); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		if err := l.Close(); err != nil {
			t.Error(err)
		}
	})

	if err := l.StartWriter(); err != nil {
		t.Fatal(err)
	}

	return l
}

func createFiles() (filecache.FileSystem, string) {
	// return &disk.FileSystem{}, t.TempDir()
	return filetesting.New(nil), "."
}
