package instacart

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"mealplan/internal/model"
)

func TestCreateShoppingList_SendsRPCAndParsesURL(t *testing.T) {
	var got rpcRequest

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"result": map[string]any{
				"share_url": "https://customers.dev.instacart.tools/store/shopping_lists/12345",
			},
		})
	}))
	defer server.Close()

	client := &Client{endpoint: server.URL, httpClient: server.Client()}
	url, err := client.CreateShoppingList(context.Background(), "Weekly Plan", []model.ShoppingItem{
		{Name: "chicken breast", Quantity: 1.5, Unit: "lb"},
	})
	if err != nil {
		t.Fatalf("CreateShoppingList returned error: %v", err)
	}
	if url != "https://customers.dev.instacart.tools/store/shopping_lists/12345" {
		t.Fatalf("unexpected URL %q", url)
	}

	if got.JSONRPC != "2.0" || got.Method != "tools/call" {
		t.Fatalf("unexpected rpc envelope: %#v", got)
	}
	if got.Params.Name != "create-shopping-list" {
		t.Fatalf("unexpected tool name %q", got.Params.Name)
	}
	if got.Params.Arguments["title"] != "Weekly Plan" {
		t.Fatalf("unexpected title %v", got.Params.Arguments["title"])
	}
	lineItems, ok := got.Params.Arguments["lineItems"].([]any)
	if !ok || len(lineItems) != 1 {
		t.Fatalf("expected 1 line item, got %#v", got.Params.Arguments["lineItems"])
	}
}

func TestCreateRecipe_RPCError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]any{
				"code":    42,
				"message": "boom",
			},
		})
	}))
	defer server.Close()

	client := &Client{endpoint: server.URL, httpClient: server.Client()}
	_, err := client.CreateRecipe(context.Background(), model.Recipe{
		Title:    "Test",
		Servings: 2,
	})
	if err == nil {
		t.Fatalf("expected error")
	}
	if !strings.Contains(err.Error(), "rpc error (42): boom") {
		t.Fatalf("unexpected error %v", err)
	}
}

func TestCreateShoppingList_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "upstream down", http.StatusBadGateway)
	}))
	defer server.Close()

	client := &Client{endpoint: server.URL, httpClient: server.Client()}
	_, err := client.CreateShoppingList(context.Background(), "Weekly Plan", nil)
	if err == nil {
		t.Fatalf("expected error")
	}
	if !strings.Contains(err.Error(), "instacart returned 502") {
		t.Fatalf("unexpected error %v", err)
	}
}

func TestExtractURL_FallbackRegex(t *testing.T) {
	url := extractURL(map[string]any{
		"nested": map[string]any{
			"value": "https://example.com/orders/abc123",
		},
	})
	if url != "https://example.com/orders/abc123" {
		t.Fatalf("unexpected fallback URL %q", url)
	}
}
