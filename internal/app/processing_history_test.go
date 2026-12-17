package app_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"testing"

	"github.com/flexera-public/flexera-cli/internal/app"
)

func TestProcessingHistoryBillMonthsListEmptyUpdatedAt(t *testing.T) {
	var tokens []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/finops-onboarding/v1/orgs/7/processing/bill-months" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		token := r.URL.Query().Get("skipToken")
		tokens = append(tokens, token)
		w.Header().Set("Content-Type", "application/json")
		switch token {
		case "":
			_, _ = io.WriteString(w, `{"kind":"finops:enterprise-bill-month-index","count":1,"values":[{"billConnectId":"one","billMonth":"202506","status":"completed"}],"downloadUrl":"","updatedAt":"","nextPage":"?skipToken=next"}`)
		case "next":
			_, _ = io.WriteString(w, `{"kind":"finops:enterprise-bill-month-index","count":1,"values":[{"billConnectId":"two","billMonth":"202507","status":"completed"}],"downloadUrl":"","updatedAt":"2025-08-16T00:00:00Z"}`)
		default:
			t.Errorf("unexpected skip token %q", token)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()

	var out bytes.Buffer
	root, _ := app.NewRootCmd(&out, io.Discard, func(string) string { return "" }, server.Client(), "test")
	root.SetArgs([]string{"finops-onboarding", "processing-history", "bill-months", "list", "--config", os.DevNull, "--access-token", "offline-token", "--org-id", "7", "--api-base-url", server.URL})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	var result struct {
		UpdatedAt *string `json:"updatedAt"`
		Values    []struct {
			BillConnectID string `json:"billConnectId"`
		} `json:"values"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.UpdatedAt == nil || *result.UpdatedAt != "" || len(result.Values) != 2 || result.Values[0].BillConnectID != "one" || result.Values[1].BillConnectID != "two" {
		t.Fatalf("unexpected result: %+v", result)
	}
	if !reflect.DeepEqual(tokens, []string{"", "next"}) {
		t.Fatalf("unexpected page tokens: %q", tokens)
	}
}
