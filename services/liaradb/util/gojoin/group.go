package gojoin

import (
	"context"
	"errors"
	"sync"
)

type Group struct {
	results []chan error
	ctx     context.Context
	cancel  context.CancelFunc
}

func New(ctx context.Context) Group {
	ctx, cancel := context.WithCancel(ctx)
	return Group{
		ctx:    ctx,
		cancel: sync.OnceFunc(cancel),
	}
}

func (g *Group) Cancel() { g.cancel() }

func (g *Group) Go(p func(context.Context) error) {
	result := make(chan error, 1)
	g.results = append(g.results, result)

	go func() {
		err := p(g.ctx)
		result <- err
		close(result)
		if err != nil {
			g.cancel()
		}
	}()
}

func (g *Group) Wait() error {
	errs := make([]error, 0, len(g.results))
	for _, r := range g.results {
		errs = append(errs, <-r)
	}
	return errors.Join(errs...)
}
