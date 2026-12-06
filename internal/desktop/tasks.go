package desktop

import (
	"context"
	"errors"
	"slices"
	"sync"

	"github.com/zeithrold/block/internal/engine"
)

type LaunchRequest struct {
	Version string `json:"version"`
	Java    string `json:"java"`
	Account string `json:"account"`
}

type Diagnostic struct {
	Check  string `json:"check"`
	State  string `json:"state"`
	Reason string `json:"reason"`
}

type Task struct {
	ID          uint64       `json:"id"`
	Name        string       `json:"name"`
	Version     string       `json:"version"`
	State       string       `json:"state"`
	Stage       string       `json:"stage"`
	Problem     string       `json:"problem"`
	Active      bool         `json:"active"`
	CanCancel   bool         `json:"canCancel"`
	ExitCode    *int         `json:"exitCode"`
	Diagnostics []Diagnostic `json:"diagnostics"`
}

type trackedTask struct {
	handle      engine.TaskHandle
	id          uint64
	version     string
	output      *logTail
	diagnostics []Diagnostic
	exitCode    *int
	finished    bool
}

func (s *Service) StartLaunch(request LaunchRequest) (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.canStartLocked(); err != nil {
		return 0, err
	}
	output := &logTail{}
	handle, err := s.engine.StartLaunch(s.ctx, engine.LaunchRequest(request), engine.LaunchOutput{Stdout: output, Stderr: output})
	if err != nil {
		return 0, err
	}
	return s.trackLocked(request.Version, handle, output, func() ([]engine.Diagnostic, error) {
		return nil, handle.Wait(context.Background())
	}), nil
}

func (s *Service) StartDoctor(request LaunchRequest) (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.canStartLocked(); err != nil {
		return 0, err
	}
	task, err := s.engine.StartDoctor(s.ctx, engine.LaunchRequest(request))
	if err != nil {
		return 0, err
	}
	return s.trackLocked(request.Version, task.TaskHandle, nil, func() ([]engine.Diagnostic, error) {
		return task.WaitReport(context.Background())
	}), nil
}

func (s *Service) canStartLocked() error {
	switch {
	case s.closed:
		return errors.New("the application is closing")
	case s.picking:
		return errors.New("finish selecting the workspace first")
	case s.engine == nil:
		return errors.New("choose a workspace first")
	}
	return nil
}

func (s *Service) trackLocked(version string, handle engine.TaskHandle, output *logTail, wait func() ([]engine.Diagnostic, error)) uint64 {
	const retainedTasks = 30
	for len(s.tasks) >= retainedTasks {
		index := slices.IndexFunc(s.tasks, func(task *trackedTask) bool { return task.finished })
		if index == -1 {
			break
		}
		s.tasks = slices.Delete(s.tasks, index, index+1)
	}
	s.nextID++
	task := &trackedTask{handle: handle, id: s.nextID, version: version, output: output}
	s.tasks = append(s.tasks, task)
	s.workers.Go(func() {
		findings, err := wait()
		s.mu.Lock()
		for _, finding := range findings {
			task.diagnostics = append(task.diagnostics, Diagnostic(finding))
		}
		var exit engine.GameExit
		if errors.As(err, &exit) {
			task.exitCode = &exit.Code
		} else if err == nil && task.output != nil {
			code := 0
			task.exitCode = &code
		}
		task.finished = true
		s.mu.Unlock()
		s.notify()
	})
	return task.id
}

func (s *Service) Tasks() []Task {
	s.mu.Lock()
	defer s.mu.Unlock()
	tasks := make([]Task, 0, len(s.tasks))
	for _, task := range slices.Backward(s.tasks) {
		snapshot := task.handle.Snapshot()
		tasks = append(tasks, Task{
			ID: task.id, Name: snapshot.Name, Version: task.version, State: string(snapshot.State),
			Stage: taskStage(s.engine, snapshot), Problem: snapshot.Problem, Active: !task.finished,
			CanCancel: !snapshot.State.Done() && snapshot.State != engine.TaskCancelling && snapshot.State != engine.TaskCommitting,
			ExitCode:  task.exitCode, Diagnostics: append([]Diagnostic{}, task.diagnostics...),
		})
	}
	return tasks
}

func (s *Service) CancelTask(id uint64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, task := range s.tasks {
		if task.id == id {
			return task.handle.Cancel()
		}
	}
	return false
}

func (s *Service) GameLog(id uint64) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, task := range s.tasks {
		if task.id == id && task.output != nil {
			return task.output.String()
		}
	}
	return ""
}

func (s *Service) hasActiveTasks() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.activeLocked()
}

func (s *Service) activeLocked() bool {
	for _, task := range s.tasks {
		if !task.finished {
			return true
		}
	}
	return false
}

func taskStage(runtime *engine.Engine, snapshot engine.TaskSnapshot) string {
	stage := snapshot.Stage
	for snapshot.WaitingOn != 0 {
		next, ok := runtime.Task(snapshot.WaitingOn)
		if !ok {
			break
		}
		if next.Stage != "" {
			stage = next.Stage
		}
		snapshot = next
	}
	return stage
}

type logTail struct {
	mu   sync.Mutex
	data []byte
}

func (l *logTail) Write(data []byte) (int, error) {
	const limit = 48 << 10
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(data) >= limit {
		l.data = append(l.data[:0], data[len(data)-limit:]...)
	} else {
		if excess := len(l.data) + len(data) - limit; excess > 0 {
			l.data = slices.Delete(l.data, 0, excess)
		}
		l.data = append(l.data, data...)
	}
	return len(data), nil
}

func (l *logTail) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return string(l.data)
}
