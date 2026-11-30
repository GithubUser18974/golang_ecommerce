package json_test

import (
	"bytes"
	"net/http/httptest"
	"testing"

	"github.com/sikozonpc/ecom/internal/json"
)

func TestRead(t *testing.T) {
	t.Run("valid json", func(t *testing.T) {
		type sample struct {
			Name string `json:"name"`
		}
		body := bytes.NewBufferString(`{"name":"laptop"}`)
		r := httptest.NewRequest("POST", "/", body)
		w := httptest.NewRecorder()

		var s sample
		if err := json.Read(w, r, &s); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if s.Name != "laptop" {
			t.Fatalf("expected laptop, got %s", s.Name)
		}
	})

	t.Run("unknown fields", func(t *testing.T) {
		type sample struct {
			Name string `json:"name"`
		}
		body := bytes.NewBufferString(`{"name":"laptop","extra":"value"}`)
		r := httptest.NewRequest("POST", "/", body)
		w := httptest.NewRecorder()

		var s sample
		if err := json.Read(w, r, &s); err == nil {
			t.Fatal("expected error for unknown fields, got nil")
		}
	})
}
