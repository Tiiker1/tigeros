package mock

import (
	"context"
	"sort"
	"strings"
	"sync"

	"github.com/Tiiker1/tigeros/internal/runtime"
)

type Runtime struct {
	mu       sync.Mutex
	created  map[string]runtime.Spec
	status   map[string]runtime.Status
	logs     map[string][]string
	nextID   int
	pingErr  error
	createID string
	fail     map[string]error
}

func New() *Runtime {
	return &Runtime{
		created: map[string]runtime.Spec{},
		status:  map[string]runtime.Status{},
		logs:    map[string][]string{},
		fail:    map[string]error{},
	}
}

func (r *Runtime) Ping(context.Context) error { return r.pingErr }
func (r *Runtime) SetPingErr(err error)       { r.pingErr = err }
func (r *Runtime) SetCreateID(id string)      { r.createID = id }
func (r *Runtime) Fail(op string, err error)  { r.mu.Lock(); defer r.mu.Unlock(); r.fail[op] = err }

func (r *Runtime) Create(_ context.Context, spec runtime.Spec) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.fail["create"]; err != nil {
		return "", err
	}
	if err := runtime.ValidateSpec(spec); err != nil {
		return "", err
	}
	r.nextID++
	id := r.createID
	if id == "" {
		id = "mock-" + strings.TrimSpace(spec.AppID)
		if id == "mock-" {
			id = "mock-1"
		}
	}
	r.created[id] = spec
	r.status[id] = runtime.Status{ID: id, Running: false, State: "created"}
	r.logs[id] = []string{"created " + spec.Name}
	return id, nil
}

func (r *Runtime) Start(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.fail["start"]; err != nil {
		return err
	}
	st, ok := r.status[id]
	if !ok {
		return runtime.ErrNotFound
	}
	st.Running = true
	st.State = "running"
	r.status[id] = st
	r.logs[id] = append(r.logs[id], "started")
	return nil
}

func (r *Runtime) Stop(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.fail["stop"]; err != nil {
		return err
	}
	st, ok := r.status[id]
	if !ok {
		return runtime.ErrNotFound
	}
	st.Running = false
	st.State = "exited"
	r.status[id] = st
	r.logs[id] = append(r.logs[id], "stopped")
	return nil
}

func (r *Runtime) Restart(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.fail["restart"]; err != nil {
		return err
	}
	st, ok := r.status[id]
	if !ok {
		return runtime.ErrNotFound
	}
	st.Running = true
	st.State = "running"
	r.status[id] = st
	r.logs[id] = append(r.logs[id], "restarted")
	return nil
}

func (r *Runtime) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.fail["delete"]; err != nil {
		return err
	}
	if _, ok := r.status[id]; !ok {
		return runtime.ErrNotFound
	}
	delete(r.status, id)
	delete(r.created, id)
	delete(r.logs, id)
	return nil
}

func (r *Runtime) Inspect(_ context.Context, id string) (runtime.Status, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	st, ok := r.status[id]
	if !ok {
		return runtime.Status{}, runtime.ErrNotFound
	}
	return st, nil
}

func (r *Runtime) Logs(_ context.Context, id string, lines int) ([]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	logs, ok := r.logs[id]
	if !ok {
		return nil, runtime.ErrNotFound
	}
	if lines <= 0 || lines > len(logs) {
		lines = len(logs)
	}
	out := make([]string, 0, lines)
	out = append(out, logs[len(logs)-lines:]...)
	return out, nil
}

func (r *Runtime) Specs() []runtime.Spec {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]runtime.Spec, 0, len(r.created))
	for _, s := range r.created {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].AppID < out[j].AppID })
	return out
}
