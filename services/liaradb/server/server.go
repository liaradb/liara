package server

import (
	"context"
	"log/slog"
	"path"
	"time"

	"github.com/cardboardrobots/errormap"
	pb "github.com/liaradb/eventsource_go/generated"
	"github.com/liaradb/liaradb/application/controller"
	"github.com/liaradb/liaradb/application/infrastructure/tablename"
	"github.com/liaradb/liaradb/server/listener"
	"github.com/liaradb/liaradb/storage/buffer"
	"github.com/liaradb/liaradb/storage/filecache"
	"github.com/liaradb/liaradb/storage/page"
	"github.com/liaradb/liaradb/storage/recovery/segment"
	"github.com/liaradb/liaradb/storage/transaction"
	"github.com/liaradb/liaradb/storage/transaction/log"
	"github.com/liaradb/liaradb/storage/transaction/record"
	"github.com/liaradb/liaradb/structure/btree/node"
	heaprecord "github.com/liaradb/liaradb/structure/heap/record"
	"google.golang.org/grpc"
)

type Server struct {
	conf      configuration
	fsys      *filecache.Cache
	s         *grpc.Server
	txManager *transaction.Manager
	services  *services
	ot        openTelemetry
}

const (
	segmentSize = 1024
	inSize      = 100
)

func New(conf configuration, fsys *filecache.Cache) *Server {
	s := buffer.New(
		fsys,
		conf.Buffers,
		int16(conf.BlockSize),
		path.Join(conf.Directory, "tenants"))

	log := log.New(
		int16(conf.BlockSize),
		segment.PageID(segmentSize),
		int64(conf.RecordSize),
		conf.WriteQueueSize,
		fsys,
		path.Join(conf.Directory, "log"))

	txManager := transaction.NewManager(log, s, inSize)

	return &Server{
		conf:      conf,
		fsys:      fsys,
		txManager: txManager,
		services:  newServices(txManager),
	}
}

// TODO: Ensure all goroutines are stopped before calling close
func (s *Server) Run(ctx context.Context) error {
	ctxMain, cancelMain := context.WithCancel(ctx)

	s.ot.init(ctxMain)

	s.txManager.Run(ctxMain, func(err error) {
		if err != nil {
			panic(err)
		}
	})

	if err := s.txManager.Recover(ctxMain, s.getPage, func(err error) {
		if err != nil {
			panic(err)
		}
	}); err != nil {
		cancelMain()
		return err
	}

	if err := s.initEventLog(ctxMain); err != nil {
		cancelMain()
		return err
	}

	defer func() {
		slog.Info("shutting down...")
		s.stopListener()
		s.close(ctx)
		cancelMain()
	}()

	ctxListen, cancelListen := WithSignal(ctxMain)
	defer cancelListen()

	s.initService()
	if err := s.listen(); err != nil {
		slog.Error("failed to listen",
			"error", err)
	}

	<-ctxListen.Done()

	return nil
}

func (s *Server) getPage(r *record.Record, b *buffer.Buffer) *page.Page {
	if tablename.IsBTree(r.FileRecordID().FileBlockID().FileName().String()) {
		return heaprecord.NewPage(b.Raw()).Page
	}

	return page.NewFromSlice(b.Raw(), node.HeaderSize, 0)
}

func (s *Server) initEventLog(ctx context.Context) error {
	return s.services.es.InitGlobalVersions(ctx,
		s.fsys,
		path.Join(s.conf.Directory, "tenants"))
}

func (s *Server) listen() error {
	return listener.Listen(s.conf.Port, s.s)
}

func (s *Server) stopListener() {
	slog.Info("closing gRPC connections...")
	s.s.GracefulStop()
	slog.Info("closing gRPC connections complete")
}

// Closing Process
//   - close gRPC requests
//   - Cancel Context
//   - Flush Log
//   - Flush Buffers
func (s *Server) close(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	slog.Info("flushing...")
	if err := s.txManager.Shutdown(ctx, time.Now()); err != nil {
		slog.Error("unable to flush",
			"error", err)
	} else {
		slog.Info("flushing complete")
	}

	if err := s.ot.shutdown(ctx); err != nil {
		slog.Error("unable to close open telemtry",
			"error", err)
	}

	slog.Info("shutdown complete")
}

func (a *Server) initService() {
	s := listener.NewServerBuilder().
		AddUnary(
			listener.LogGRPC(),
			listener.ErrorInterceptor(errormap.GetStatusCodeGRPC),
		).
		AddStream(
			listener.LogStreamGRPC(),
			listener.ErrorInterceptorStream(errormap.GetStatusCodeGRPC),
		).
		Build()

	_, err := a.createRepositories()
	if err != nil {
		slog.Error("create repositories",
			"error", err)
		panic(err)
	}

	pb.RegisterEventSourceServiceServer(s, controller.NewEventSourceController(
		a.services.es,
		a.services.os,
		a.services.ts,
	))

	a.s = s
}

type repositories struct {
}

func (s *Server) createRepositories() (*repositories, error) {
	return &repositories{}, nil
}
