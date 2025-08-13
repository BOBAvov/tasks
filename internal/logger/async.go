package logger

import (
	"context"
	"encoding/json"
	"io"
	"sync"
	"sync/atomic"
	"time"
)

type Event struct {
	TS     time.Time      `json:"ts"`
	Level  string         `json:"level"`
	Msg    string         `json:"msg"`
	Fields map[string]any `json:"fields,omitempty"`
}

type AsyncLogger struct {
	out     io.Writer
	ch      chan Event
	wg      sync.WaitGroup
	dropped uint64
	once    sync.Once
}

func NewAsyncLogger(w io.Writer, buf int) *AsyncLogger {
	if buf <= 0 {
		buf = 128
	}
	l := &AsyncLogger{
		out: w,
		ch:  make(chan Event, buf),
	}
	l.wg.Add(1)
	go l.loop()
	return l
}

func (l *AsyncLogger) loop() {
	defer l.wg.Done()
	enc := json.NewEncoder(l.out)
	for ev := range l.ch {
		_ = enc.Encode(ev)
	}
}

func (l *AsyncLogger) log(level, msg string, fields map[string]any) {
	ev := Event{
		TS:     time.Now().UTC(),
		Level:  level,
		Msg:    msg,
		Fields: fields,
	}
	// неблокирующая отправка, чтобы не тормозить обработку запросов
	select {
	case l.ch <- ev:
	default:
		atomic.AddUint64(&l.dropped, 1)
	}
}

func (l *AsyncLogger) Info(msg string, fields map[string]any)  { l.log("INFO", msg, fields) }
func (l *AsyncLogger) Error(msg string, fields map[string]any) { l.log("ERROR", msg, fields) }

type Stats struct {
	Dropped uint64 `json:"dropped"`
}

func (l *AsyncLogger) Stats() Stats {
	return Stats{Dropped: atomic.LoadUint64(&l.dropped)}
}

func (l *AsyncLogger) Close(ctx context.Context) error {
	l.once.Do(func() {
		close(l.ch)
	})
	done := make(chan struct{})
	go func() {
		defer close(done)
		l.wg.Wait()
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		return nil
	}
}
