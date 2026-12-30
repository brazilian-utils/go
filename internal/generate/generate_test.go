package generate

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestFetch(t *testing.T) {
	retryDelay = 0
	calls := map[string]int{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls[r.URL.Path]++
		switch r.URL.Path {
		case "/ok":
			cookie, err := r.Cookie("a")
			if err == nil {
				_, _ = w.Write([]byte(cookie.Value))
			}
		case "/busy":
			if calls[r.URL.Path] < attempts {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			_, _ = w.Write([]byte("ok"))
		case "/down":
			w.WriteHeader(http.StatusBadGateway)
		case "/missing":
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	tests := []struct {
		path, expected string
		fails          bool
		calls          int
	}{
		{"/ok", "1", false, 1},
		{"/busy", "ok", false, attempts},
		{"/down", "", true, attempts},
		{"/missing", "", true, 1},
		{"/empty", "", true, attempts},
	}
	for _, table := range tests {
		body, err := Fetch(server.URL+table.path, &http.Cookie{Name: "a", Value: "1"})
		if string(body) != table.expected || (err != nil) != table.fails || calls[table.path] != table.calls {
			t.Errorf("Failing for %s \t Expected: %q, %d calls | Received: %q, %v, %d calls", table.path, table.expected, table.calls, body, err, calls[table.path])
		}
	}
}

func TestText(t *testing.T) {
	if text, err := Latin1([]byte("a\xe7\xe3o \x96")); err != nil || text != "ação –" {
		t.Errorf("Received: %q, %v", text, err)
	}
	if text := Collapse(" a \n\u00a0 b "); text != "a b" {
		t.Errorf("Received: %q", text)
	}
}

func TestWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	content := func() string {
		raw, _ := os.ReadFile(path)
		return string(raw)
	}
	file := map[string]string{"b": "<é>", "a": "&"}
	if err := Write(path, file, "", 0, 1); err == nil || content() != "" {
		t.Errorf("an empty table was written: %v", err)
	}
	if err := Write(path, file, "", 0, 0); err == nil {
		t.Error("a minimum of 0 was accepted")
	}
	expected := `{"a":"&","b":"<é>"}` + "\n"
	for range 2 {
		if err := Write(path, file, "", 2, 2); err != nil || content() != expected {
			t.Errorf("Expected: %q | Received: %q, %v", expected, content(), err)
		}
	}
	if err := Write(path, map[string]string{}, "", 1, 2); err == nil || content() != expected {
		t.Errorf("a short table replaced the file: %q, %v", content(), err)
	}
	var loaded map[string]string
	if err := Load(path, &loaded); err != nil || loaded["b"] != "<é>" {
		t.Errorf("Received: %v, %v", loaded, err)
	}
	if err := Load(path+"x", &loaded); err == nil {
		t.Error("a missing file was loaded")
	}
	if entries, _ := os.ReadDir(filepath.Dir(path)); len(entries) != 1 {
		t.Errorf("temporary files were left behind: %v", entries)
	}
}
