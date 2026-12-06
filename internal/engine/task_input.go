package engine

import (
	"context"
	"errors"
)

// InputRequestID identifies one request within a task. Zero means that the task
// has no pending input.
type InputRequestID uint64

var ErrInputNotPending = errors.New("task is no longer waiting for this input")

type pendingInput struct {
	payload any
	reply   chan any
}

func (t *task) clearInput() {
	t.InputID = 0
	t.input = nil
}

func (r taskRun) awaitInput(payload any) (any, error) {
	return r.awaitInputUntil(r.ctx, payload)
}

func (r taskRun) awaitInputUntil(ctx context.Context, payload any) (any, error) {
	return r.awaitInputWithUpdate(ctx, payload, nil)
}

// awaitInputWithUpdate can enrich a visible prompt without changing its request ID.
func (r taskRun) awaitInputWithUpdate(ctx context.Context, payload any, update func(context.Context) any) (any, error) {
	s := r.scheduler
	s.mu.Lock()
	if err := r.cancellation(); err != nil {
		s.mu.Unlock()
		return nil, err
	}
	if err := context.Cause(ctx); err != nil {
		s.mu.Unlock()
		return nil, err
	}
	input := &pendingInput{payload: payload, reply: make(chan any, 1)}
	r.task.input = input
	r.task.InputID = InputRequestID(r.task.Revision + 1)
	r.task.State = TaskWaitingForInput
	s.publish(r.task, TaskChanged)
	s.mu.Unlock()

	if update != nil {
		updateCtx, cancel := context.WithCancel(ctx)
		done := make(chan struct{})
		go func() {
			defer close(done)
			updated := update(updateCtx)
			s.mu.Lock()
			defer s.mu.Unlock()
			if r.task.input == input && updated != nil && updateCtx.Err() == nil {
				input.payload = updated
				s.publish(r.task, TaskChanged)
			}
		}()
		defer func() {
			cancel()
			<-done
		}()
	}

	select {
	case reply := <-input.reply:
		return reply, context.Cause(ctx)
	case <-ctx.Done():
		s.mu.Lock()
		if r.task.input == input {
			r.task.clearInput()
			r.task.State = TaskRunning
			s.publish(r.task, TaskChanged)
		}
		s.mu.Unlock()
		return nil, context.Cause(ctx)
	}
}

func (h TaskHandle) inputPayload(id InputRequestID) any {
	s := h.scheduler
	s.mu.Lock()
	defer s.mu.Unlock()
	if id == 0 || h.task.InputID != id {
		return nil
	}
	return h.task.input.payload
}

func (h TaskHandle) submitInput(id InputRequestID, reply any) error {
	s := h.scheduler
	s.mu.Lock()
	defer s.mu.Unlock()
	t := h.task
	if t.caller != nil && t.caller.Err() != nil {
		s.cancel(t, t.caller.Err())
	}
	if id == 0 || t.InputID != id {
		return ErrInputNotPending
	}
	input := t.input
	t.clearInput()
	t.State = TaskRunning
	s.publish(t, TaskChanged)
	input.reply <- reply
	return nil
}
