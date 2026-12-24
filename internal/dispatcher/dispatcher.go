package dispatcher

import (
	"context"
	"errors"
	"hash/fnv"

	"turtle/internal/application"
)

type job struct {
	ctx context.Context
	m   application.Message
	out chan application.Result
}

type Dispatcher struct {
	queues [32]chan job
	done   <-chan struct{}
}

func New(ctx context.Context, handle func(context.Context, application.Message) application.Result) *Dispatcher {
	a := &Dispatcher{done: ctx.Done()}
	for i := range a.queues {
		q := make(chan job, 32)
		a.queues[i] = q
		go func() {
			for {
				select {
				case <-ctx.Done():
					return
				case j := <-q:
					j.out <- handle(j.ctx, j.m)
				}
			}
		}()
	}
	return a
}

func (a *Dispatcher) Handle(ctx context.Context, m application.Message) application.Result {
	h := fnv.New32a()
	h.Write([]byte(m.Group))
	j := job{ctx, m, make(chan application.Result, 1)}
	select {
	case a.queues[h.Sum32()%uint32(len(a.queues))] <- j:
	default:
		return application.Result{Err: errors.New("队列已满")}
	}
	select {
	case r := <-j.out:
		return r
	case <-a.done:
		return application.Result{Err: context.Canceled}
	case <-ctx.Done():
		return application.Result{Err: ctx.Err()}
	}
}
