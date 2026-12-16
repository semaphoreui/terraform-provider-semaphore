package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"sync"
	"testing"
)

// fakeSemaphore is an in-memory stand-in for the SemaphoreUI API used by unit
// tests that need a full plan/apply/import cycle without a live server.
//
// Objects are stored as the raw JSON maps clients sent, and a PUT replaces the
// whole stored object, as SemaphoreUI's template and environment updates do.
// Any attribute the provider fails to send is therefore lost, which is what
// the preservation tests check for.
type fakeSemaphore struct {
	t       *testing.T
	mu      sync.Mutex
	nextID  int64
	objects map[string]map[string]any
	server  *httptest.Server
}

var fakeSemaphorePath = regexp.MustCompile(`^/api/project/(\d+)/(templates|environment)(?:/(\d+))?$`)

func newFakeSemaphore(t *testing.T) *fakeSemaphore {
	t.Helper()
	f := &fakeSemaphore{t: t, nextID: 100, objects: map[string]map[string]any{}}
	f.server = httptest.NewServer(http.HandlerFunc(f.handle))
	t.Cleanup(f.server.Close)
	return f
}

func fakeSemaphoreKey(projectID string, collection string, id int64) string {
	return fmt.Sprintf("%s/%s/%d", projectID, collection, id)
}

// seed stores obj as if it had been created through the SemaphoreUI web UI.
func (f *fakeSemaphore) seed(projectID int64, collection string, id int64, obj map[string]any) {
	f.mu.Lock()
	defer f.mu.Unlock()
	obj["id"] = id
	obj["project_id"] = projectID
	f.objects[fakeSemaphoreKey(strconv.FormatInt(projectID, 10), collection, id)] = obj
}

// object returns the stored object, or nil if it does not exist.
func (f *fakeSemaphore) object(projectID int64, collection string, id int64) map[string]any {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.objects[fakeSemaphoreKey(strconv.FormatInt(projectID, 10), collection, id)]
}

func (f *fakeSemaphore) providerConfig() string {
	return fmt.Sprintf(`
provider "semaphoreui" {
  api_base_url = "%s/api"
  api_token    = "test"
}
`, f.server.URL)
}

func (f *fakeSemaphore) handle(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	m := fakeSemaphorePath.FindStringSubmatch(r.URL.Path)
	if m == nil {
		http.NotFound(w, r)
		return
	}
	projectID, collection := m[1], m[2]

	var body map[string]any
	if r.Method == http.MethodPost || r.Method == http.MethodPut {
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	if m[3] == "" {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		f.nextID++
		body["id"] = f.nextID
		f.objects[fakeSemaphoreKey(projectID, collection, f.nextID)] = body
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(body)
		return
	}

	id, _ := strconv.ParseInt(m[3], 10, 64)
	key := fakeSemaphoreKey(projectID, collection, id)
	stored, ok := f.objects[key]
	if !ok {
		http.NotFound(w, r)
		return
	}
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(stored)
	case http.MethodPut:
		body["id"] = id
		body["project_id"] = stored["project_id"]
		f.objects[key] = body
		w.WriteHeader(http.StatusNoContent)
	case http.MethodDelete:
		delete(f.objects, key)
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
