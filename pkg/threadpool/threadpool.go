package threadpool

import (
	"context"
	"errors"
	"log"
	"sync"
)

type ThreadPool struct {
	JobChannel     chan Job
	JobChannelSize int
	wg             sync.WaitGroup
	workerNum      int
	handlerMap     map[string]func(job Job)
	ctx            context.Context
	cancel         context.CancelFunc
	closed         bool
}

func NewThreadPool(handlerMap map[string]func(job Job), channelSize int) *ThreadPool {
	ctx, cancel := context.WithCancel(context.Background())
	return &ThreadPool{
		JobChannel:     make(chan Job, channelSize),
		JobChannelSize: channelSize,
		wg:             sync.WaitGroup{},
		handlerMap:     handlerMap,
		ctx:            ctx,
		cancel:         cancel,
		closed:         false,
	}
}

func (p *ThreadPool) worker() {
	defer p.wg.Done()
	for {
		select {
		case <-p.ctx.Done():
			return
		case job := <-p.JobChannel:
			if handler, ok := p.handlerMap[job.Type]; ok {
				handler(job)
			} else {
				log.Printf("no handler for job type %s", job.Type)
			}
		}
	}
}

func (p *ThreadPool) AddWorker(workerNum int) error {
	if p.closed {
		return errors.New("threadpool is closed, can not add worker")
	}
	p.workerNum += workerNum
	for i := 0; i < workerNum; i++ {
		p.wg.Add(1)
		go p.worker()
	}
	return nil
}

func (p *ThreadPool) SubmitJob(job Job) error {
	if p.closed {
		return errors.New("threadpool is closed, can not submit job")
	}
	if len(p.JobChannel) >= p.JobChannelSize {
		return errors.New("threadpool job channel is full, can not submit job")
	}
	p.JobChannel <- job
	return nil
}

func (p *ThreadPool) Close() error {
	if p.closed {
		return errors.New("threadpool is closed, can not close")
	}
	p.closed = true
	p.cancel()
	p.wg.Wait()
	close(p.JobChannel)
	return nil
}
