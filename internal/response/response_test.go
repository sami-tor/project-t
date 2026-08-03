package response

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	perr "github.com/project-t/projectt/internal/errors"
)

// decodeBody parses the recorded response body as JSON into a generic map.
func decodeBody(t *testing.T, rr *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &m); err != nil {
		t.Fatalf("failed to decode body %q: %v", rr.Body.String(), err)
	}
	return m
}

func TestWriterJSON(t *testing.T) {
	t.Parallel()
	rr := httptest.NewRecorder()
	w := NewWriter(rr)
	w.JSON(http.StatusOK, map[string]string{"hello": "world"})

	if got := rr.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}
	if ct := rr.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want %q", ct, "application/json; charset=utf-8")
	}
	m := decodeBody(t, rr)
	if got, _ := m["hello"].(string); got != "world" {
		t.Fatalf("m[hello] = %q, want %q", got, "world")
	}
}

func TestWriterError(t *testing.T) {
	t.Parallel()
	rr := httptest.NewRecorder()
	w := NewWriter(rr)
	details := map[string]any{"field": "name"}
	w.Error(http.StatusBadRequest, "invalid_input", "name is required", details)

	if got := rr.Code; got != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", got, http.StatusBadRequest)
	}
	if ct := rr.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want %q", ct, "application/json; charset=utf-8")
	}
	m := decodeBody(t, rr)
	errObj, ok := m["error"].(map[string]any)
	if !ok {
		t.Fatalf("m[error] = %T, want map[string]any", m["error"])
	}
	if got, _ := errObj["code"].(string); got != "invalid_input" {
		t.Fatalf("code = %q, want %q", got, "invalid_input")
	}
	if got, _ := errObj["message"].(string); got != "name is required" {
		t.Fatalf("message = %q, want %q", got, "name is required")
	}
	d, ok := errObj["details"].(map[string]any)
	if !ok {
		t.Fatalf("details = %T, want map[string]any", errObj["details"])
	}
	if got, _ := d["field"].(string); got != "name" {
		t.Fatalf("details[field] = %q, want %q", got, "name")
	}
}

func TestWriterErrorNilDetails(t *testing.T) {
	t.Parallel()
	rr := httptest.NewRecorder()
	w := NewWriter(rr)
	w.Error(http.StatusNotFound, "not_found", "missing", nil)

	m := decodeBody(t, rr)
	errObj, _ := m["error"].(map[string]any)
	if _, present := errObj["details"]; present {
		t.Fatal("details should be omitted when nil")
	}
}

func TestWriterNoContent(t *testing.T) {
	t.Parallel()
	rr := httptest.NewRecorder()
	w := NewWriter(rr)
	w.NoContent(http.StatusNoContent)

	if got := rr.Code; got != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", got, http.StatusNoContent)
	}
	if rr.Body.Len() != 0 {
		t.Fatalf("body = %q, want empty", rr.Body.String())
	}
}

func TestWriterHeader(t *testing.T) {
	t.Parallel()
	rr := httptest.NewRecorder()
	w := NewWriter(rr)
	w.Header().Set("X-Custom", "value")
	if got := rr.Header().Get("X-Custom"); got != "value" {
		t.Fatalf("X-Custom = %q, want %q", got, "value")
	}
}

func TestWriteJSON(t *testing.T) {
	t.Parallel()
	rr := httptest.NewRecorder()
	WriteJSON(rr, http.StatusCreated, map[string]int{"count": 42})

	if got := rr.Code; got != http.StatusCreated {
		t.Fatalf("status = %d, want %d", got, http.StatusCreated)
	}
	if ct := rr.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want %q", ct, "application/json; charset=utf-8")
	}
	m := decodeBody(t, rr)
	if got, _ := m["count"].(float64); got != 42 {
		t.Fatalf("m[count] = %v, want 42", got)
	}
}

func TestWriteErrorWithTypedError(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
		wantMsg    string
	}{
		{
			name:       "not found maps to 404",
			err:        perr.New(perr.CodeNotFound, "ioc not found"),
			wantStatus: http.StatusNotFound,
			wantCode:   "not_found",
			wantMsg:    "ioc not found",
		},
		{
			name:       "invalid input maps to 400",
			err:        perr.New(perr.CodeInvalidInput, "bad request"),
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_input",
			wantMsg:    "bad request",
		},
		{
			name:       "rate limited maps to 429",
			err:        perr.New(perr.CodeRateLimited, "too many requests"),
			wantStatus: http.StatusTooManyRequests,
			wantCode:   "rate_limited",
			wantMsg:    "too many requests",
		},
		{
			name:       "timeout maps to 504",
			err:        perr.New(perr.CodeTimeout, "request timed out"),
			wantStatus: http.StatusGatewayTimeout,
			wantCode:   "timeout",
			wantMsg:    "request timed out",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rr := httptest.NewRecorder()
			WriteError(rr, tc.err)

			if got := rr.Code; got != tc.wantStatus {
				t.Fatalf("status = %d, want %d", got, tc.wantStatus)
			}
			m := decodeBody(t, rr)
			errObj, _ := m["error"].(map[string]any)
			if got, _ := errObj["code"].(string); got != tc.wantCode {
				t.Fatalf("code = %q, want %q", got, tc.wantCode)
			}
			if got, _ := errObj["message"].(string); got != tc.wantMsg {
				t.Fatalf("message = %q, want %q", got, tc.wantMsg)
			}
		})
	}
}

func TestWriteErrorWithWrappedError(t *testing.T) {
	t.Parallel()
	cause := errors.New("connection refused")
	wrapped := perr.Wrap(perr.CodeProviderError, "provider call failed", cause)

	rr := httptest.NewRecorder()
	WriteError(rr, wrapped)

	if got := rr.Code; got != http.StatusBadGateway {
		t.Fatalf("status = %d, want %d", got, http.StatusBadGateway)
	}
	m := decodeBody(t, rr)
	errObj, _ := m["error"].(map[string]any)
	if got, _ := errObj["code"].(string); got != "provider_error" {
		t.Fatalf("code = %q, want %q", got, "provider_error")
	}
	if got, _ := errObj["message"].(string); got != "provider call failed" {
		t.Fatalf("message = %q, want %q", got, "provider call failed")
	}
}

func TestWriteErrorWithPlainError(t *testing.T) {
	t.Parallel()
	rr := httptest.NewRecorder()
	WriteError(rr, errors.New("something broke"))

	if got := rr.Code; got != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", got, http.StatusInternalServerError)
	}
	m := decodeBody(t, rr)
	errObj, _ := m["error"].(map[string]any)
	if got, _ := errObj["code"].(string); got != "internal" {
		t.Fatalf("code = %q, want %q", got, "internal")
	}
	if got, _ := errObj["message"].(string); got != "something broke" {
		t.Fatalf("message = %q, want %q", got, "something broke")
	}
}

func TestWriteErrorWithNil(t *testing.T) {
	t.Parallel()
	rr := httptest.NewRecorder()
	WriteError(rr, nil)

	if got := rr.Code; got != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", got, http.StatusInternalServerError)
	}
	m := decodeBody(t, rr)
	errObj, _ := m["error"].(map[string]any)
	if got, _ := errObj["code"].(string); got != "internal" {
		t.Fatalf("code = %q, want %q", got, "internal")
	}
}

func TestWriteErrorWithDetails(t *testing.T) {
	t.Parallel()
	e := perr.New(perr.CodeValidationFailed, "validation failed")
	e.Details = map[string]any{"fields": []string{"name", "email"}}

	rr := httptest.NewRecorder()
	WriteError(rr, e)

	if got := rr.Code; got != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d", got, http.StatusUnprocessableEntity)
	}
	m := decodeBody(t, rr)
	errObj, _ := m["error"].(map[string]any)
	d, ok := errObj["details"].(map[string]any)
	if !ok {
		t.Fatalf("details = %T, want map[string]any", errObj["details"])
	}
	fields, ok := d["fields"].([]any)
	if !ok {
		t.Fatalf("details[fields] = %T, want []any", d["fields"])
	}
	if len(fields) != 2 {
		t.Fatalf("len(fields) = %d, want 2", len(fields))
	}
}

func TestPaginationToMap(t *testing.T) {
	t.Parallel()
	p := Pagination{
		Total:      100,
		Page:       3,
		PageSize:   20,
		TotalPages: 5,
	}
	m := p.ToMap()
	tests := []struct {
		key  string
		want any
	}{
		{"total", int64(100)},
		{"page", 3},
		{"page_size", 20},
		{"total_pages", 5},
	}
	for _, tc := range tests {
		if got := m[tc.key]; got != tc.want {
			t.Fatalf("m[%q] = %v, want %v", tc.key, got, tc.want)
		}
	}
}

func TestWritePaginated(t *testing.T) {
	t.Parallel()
	rr := httptest.NewRecorder()
	data := []string{"a", "b", "c"}
	pagination := Pagination{
		Total:      3,
		Page:       1,
		PageSize:   10,
		TotalPages: 1,
	}
	WritePaginated(rr, http.StatusOK, data, pagination)

	if got := rr.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}
	if ct := rr.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want %q", ct, "application/json; charset=utf-8")
	}
	m := decodeBody(t, rr)
	dataArr, ok := m["data"].([]any)
	if !ok {
		t.Fatalf("m[data] = %T, want []any", m["data"])
	}
	if len(dataArr) != 3 {
		t.Fatalf("len(data) = %d, want 3", len(dataArr))
	}
	p, ok := m["pagination"].(map[string]any)
	if !ok {
		t.Fatalf("m[pagination] = %T, want map[string]any", m["pagination"])
	}
	if got, _ := p["total"].(float64); got != 3 {
		t.Fatalf("pagination[total] = %v, want 3", got)
	}
	if got, _ := p["total_pages"].(float64); got != 1 {
		t.Fatalf("pagination[total_pages] = %v, want 1", got)
	}
}
