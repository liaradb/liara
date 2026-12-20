package controller

import (
	"context"
	"iter"

	"github.com/liaradb/liaradb/application/domain/command"
	"github.com/liaradb/liaradb/application/domain/entity"
	"github.com/liaradb/liaradb/application/domain/globalversion"
	"github.com/liaradb/liaradb/application/domain/query"
	"github.com/liaradb/liaradb/application/domain/value"
)

type EventService interface {
	Append(
		ctx context.Context,
		cmd command.AppendEvent,
	) error

	Get(
		ctx context.Context,
		tid value.TenantID,
		partitionID value.PartitionID,
		id value.AggregateID,
	) iter.Seq2[*entity.Event, error]

	GetAfterGlobalVersion(
		ctx context.Context,
		tid value.TenantID,
		version globalversion.GlobalVersion,
		sub value.SubVersion,
		pid value.PartitionID,
		limit value.Limit,
	) iter.Seq2[*entity.Event, error]

	GetByAggregateIDAndName(
		ctx context.Context,
		tid value.TenantID,
		pid value.PartitionID,
		id value.AggregateID,
		name value.AggregateName,
	) iter.Seq2[*entity.Event, error]

	GetByOutbox(
		ctx context.Context,
		tid value.TenantID,
		outboxID value.OutboxID,
		limit value.Limit,
	) iter.Seq2[*entity.Event, error]

	TestIdempotency(
		ctx context.Context,
		qry query.TestIdempotency,
	) (result bool, err error)
}
