package controller

import (
	"context"

	pb "github.com/liaradb/eventsource_go/generated"
	"github.com/liaradb/liaradb/application/domain/command"
	"github.com/liaradb/liaradb/application/domain/globalversion"
	"github.com/liaradb/liaradb/application/domain/query"
	"github.com/liaradb/liaradb/application/domain/value"
)

type EventSourceController struct {
	pb.UnimplementedEventSourceServiceServer
	eventService  EventService
	outboxService OutboxService
	tenantService TenantService
}

func NewEventSourceController(
	eventService EventService,
	outboxService OutboxService,
	tenantService TenantService,
) *EventSourceController {
	return &EventSourceController{
		eventService:  eventService,
		outboxService: outboxService,
		tenantService: tenantService,
	}
}

func (esc *EventSourceController) Append(
	ctx context.Context,
	request *pb.AppendRequest,
) (*pb.AppendResponse, error) {
	cmd, err := dtoToAppendEvent(request)
	if err != nil {
		return nil, err
	}

	aggregateIDs := make([]string, 0, len(cmd.Events))
	for _, e := range request.Events {
		aggregateIDs = append(aggregateIDs, e.AggregateId)
	}
	traceAppend(ctx, cmd.TenantID.String(), cmd.CorrelationID.String(), aggregateIDs)

	if err := esc.eventService.Append(ctx, cmd); err != nil {
		return nil, err
	}

	return &pb.AppendResponse{}, nil
}

func (esc *EventSourceController) TestIdempotency(
	ctx context.Context,
	request *pb.TestIdempotencyRequest,
) (*pb.TestIdempotencyResponse, error) {
	tid, err := value.NewTenantIDFromString(request.TenantId)
	if err != nil {
		return nil, err
	}

	rid, err := value.NewRequestIDFromString(request.RequestId)
	if err != nil {
		return nil, err
	}

	ok, err := esc.eventService.TestIdempotency(ctx, query.TestIdempotency{
		TenantID:  tid,
		RequestID: rid})
	if err != nil {
		return nil, err
	}

	return &pb.TestIdempotencyResponse{
		Ok: ok,
	}, nil
}

func (esc *EventSourceController) Get(
	request *pb.GetRequest,
	stream pb.EventSourceService_GetServer,
) error {
	tid, err := value.NewTenantIDFromString(request.TenantId)
	if err != nil {
		return err
	}

	for row, err := range esc.eventService.Get(stream.Context(),
		tid,
		value.NewPartitionID(request.PartitionId),
		value.NewAggregateID(request.AggregateId),
	) {
		if err != nil {
			return err
		}

		if err := stream.Send(eventToDTO(row)); err != nil {
			return err
		}
	}
	return nil
}

func (esc *EventSourceController) GetByAggregateIDAndName(
	request *pb.GetByAggregateIDAndNameRequest,
	stream pb.EventSourceService_GetByAggregateIDAndNameServer,
) error {
	tid, err := value.NewTenantIDFromString(request.TenantId)
	if err != nil {
		return err
	}

	for row, err := range esc.eventService.GetByAggregateIDAndName(stream.Context(),
		tid,
		value.NewPartitionID(request.PartitionId),
		value.NewAggregateID(request.AggregateId),
		value.NewAggregateName(request.Name)) {
		if err != nil {
			return err
		}

		if err := stream.Send(eventToDTO(row)); err != nil {
			return err
		}
	}
	return nil
}

func (esc *EventSourceController) GetAfterGlobalVersion(
	request *pb.GetAfterGlobalVersionRequest,
	stream pb.EventSourceService_GetAfterGlobalVersionServer,
) error {
	tid, err := value.NewTenantIDFromString(request.TenantId)
	if err != nil {
		return err
	}

	for row, err := range esc.eventService.GetAfterGlobalVersion(stream.Context(),
		tid,
		globalversion.New(request.GlobalVersion),
		value.NewSubVersion(request.SubVersion),
		value.NewPartitionID(request.PartitionId),
		value.Limit(request.Limit)) {
		if err != nil {
			return err
		}

		if err := stream.Send(eventToDTO(row)); err != nil {
			return err
		}
	}
	return nil
}

func (esc *EventSourceController) GetByOutbox(
	request *pb.GetByOutboxRequest,
	stream pb.EventSourceService_GetByOutboxServer,
) error {
	tid, err := value.NewTenantIDFromString(request.TenantId)
	if err != nil {
		return err
	}

	oid, err := value.NewOutboxIDFromString(request.OutboxId)
	if err != nil {
		return err
	}

	for row, err := range esc.eventService.GetByOutbox(stream.Context(),
		tid,
		oid,
		value.Limit(request.Limit)) {
		if err != nil {
			return err
		}

		if err := stream.Send(eventToDTO(row)); err != nil {
			return err
		}
	}
	return nil
}

func (esc *EventSourceController) CreateOutbox(
	ctx context.Context,
	request *pb.CreateOutboxRequest,
) (*pb.CreateOutboxResponse, error) {
	tid, err := value.NewTenantIDFromString(request.TenantId)
	if err != nil {
		return nil, err
	}

	outboxID, err := esc.outboxService.CreateOutbox(ctx,
		tid,
		value.NewPartitionID(request.PartitionId))
	if err != nil {
		return nil, err
	}

	return &pb.CreateOutboxResponse{
		OutboxId: outboxID.String(),
	}, nil
}

func (esc *EventSourceController) GetOutbox(
	ctx context.Context,
	request *pb.GetOutboxRequest,
) (*pb.GetOutboxResponse, error) {
	oid, err := value.NewOutboxIDFromString(request.OutboxId)
	if err != nil {
		return nil, err
	}

	tid, err := value.NewTenantIDFromString(request.TenantId)
	if err != nil {
		return nil, err
	}

	result, err := esc.outboxService.GetOutbox(ctx,
		tid,
		oid)
	if err != nil {
		return nil, err
	}

	return outboxToResponse(result), nil
}

func (esc *EventSourceController) UpdateOutboxPosition(
	ctx context.Context,
	request *pb.UpdateOutboxPositionRequest,
) (*pb.UpdateOutboxPositionResponse, error) {
	oid, err := value.NewOutboxIDFromString(request.OutboxId)
	if err != nil {
		return nil, err
	}

	tid, err := value.NewTenantIDFromString(request.TenantId)
	if err != nil {
		return nil, err
	}

	if err := esc.outboxService.UpdateOutboxPosition(ctx,
		tid,
		oid,
		globalversion.New(request.GlobalVersion),
		value.NewSubVersion(request.SubVersion)); err != nil {
		return nil, err
	}

	return &pb.UpdateOutboxPositionResponse{}, nil
}

func (esc *EventSourceController) CreateTenant(ctx context.Context, request *pb.CreateTenantRequest) (*pb.CreateTenantReponse, error) {
	id, err := esc.tenantService.Create(ctx, command.CreateTenant{
		TenantName: value.NewTenantName(request.Name),
	})
	if err != nil {
		return nil, err
	}

	return &pb.CreateTenantReponse{
		TenantId: id.String(),
	}, nil
}

func (esc *EventSourceController) DeleteTenant(ctx context.Context, request *pb.DeleteTenantRequest) (*pb.DeleteTenantResponse, error) {
	tid, err := value.NewTenantIDFromString(request.TenantId)
	if err != nil {
		return nil, err
	}

	if err := esc.tenantService.Delete(ctx, command.DeleteTenant{
		TenantID: tid,
	}); err != nil {
		return nil, err
	}

	return &pb.DeleteTenantResponse{}, nil
}

func (esc *EventSourceController) RenameTenant(ctx context.Context, request *pb.RenameTenantRequest) (*pb.RenameTenantResponse, error) {
	tid, err := value.NewTenantIDFromString(request.TenantId)
	if err != nil {
		return nil, err
	}

	if err := esc.tenantService.Rename(ctx, command.RenameTenant{
		TenantID:   tid,
		TenantName: value.NewTenantName(request.Name),
	}); err != nil {
		return nil, err
	}

	return &pb.RenameTenantResponse{}, nil
}

func (esc *EventSourceController) GetTenant(ctx context.Context, request *pb.GetTenantRequest) (*pb.GetTenantResponse, error) {
	tid, err := value.NewTenantIDFromString(request.TenantId)
	if err != nil {
		return nil, err
	}

	t, err := esc.tenantService.Get(ctx, tid)
	if err != nil {
		return nil, err
	}

	return &pb.GetTenantResponse{
		Tenant: tenantToDTO(t),
	}, nil
}

func (esc *EventSourceController) ListOutboxes(request *pb.ListOutboxesRequest, stream pb.EventSourceService_ListOutboxesServer) error {
	tid, err := value.NewTenantIDFromString(request.TenantId)
	if err != nil {
		return err
	}

	for o, err := range esc.outboxService.ListOutboxes(stream.Context(), tid) {
		if err != nil {
			return err
		}

		if err := stream.Send(outboxToDTO(o)); err != nil {
			return err
		}
	}
	return nil
}

func (esc *EventSourceController) ListTenants(request *pb.ListTenantsRequest, stream pb.EventSourceService_ListTenantsServer) error {
	for t, err := range esc.tenantService.List(stream.Context(), 0, 0) {
		if err != nil {
			return err
		}

		if err := stream.Send(tenantToDTO(t)); err != nil {
			return err
		}
	}
	return nil
}
