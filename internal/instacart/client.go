package instacart

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"mealplan/internal/model"
)

type Client struct {
	endpoint   string
	httpClient *http.Client
}

func New(endpoint string) *Client {
	return &Client{
		endpoint: endpoint,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type rpcRequest struct {
	JSONRPC string    `json:"jsonrpc"`
	Method  string    `json:"method"`
	Params  rpcParams `json:"params"`
	ID      string    `json:"id"`
}

type rpcParams struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

type rpcResponse struct {
	Result map[string]any `json:"result"`
	Error  *rpcError      `json:"error"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (c *Client) CreateShoppingList(ctx context.Context, title string, items []model.ShoppingItem) (string, error) {
	lineItems := make([]map[string]any, 0, len(items))
	for _, item := range items {
		lineItems = append(lineItems, map[string]any{
			"name":     item.Name,
			"quantity": item.Quantity,
			"unit":     item.Unit,
		})
	}

	result, err := c.callTool(ctx, "create-shopping-list", map[string]any{
		"title":     title,
		"lineItems": lineItems,
	})
	if err != nil {
		return "", err
	}

	return extractURL(result), nil
}

func (c *Client) CreateRecipe(ctx context.Context, recipe model.Recipe) (string, error) {
	ingredients := make([]map[string]any, 0, len(recipe.Ingredients))
	for _, ing := range recipe.Ingredients {
		ingredients = append(ingredients, map[string]any{
			"name":     ing.Name,
			"quantity": ing.Quantity,
			"unit":     ing.Unit,
		})
	}

	result, err := c.callTool(ctx, "create-recipe", map[string]any{
		"title":        recipe.Title,
		"servings":     recipe.Servings,
		"ingredients":  ingredients,
		"instructions": recipe.Instructions,
	})
	if err != nil {
		return "", err
	}

	return extractURL(result), nil
}

func (c *Client) callTool(ctx context.Context, toolName string, args map[string]any) (map[string]any, error) {
	if c.endpoint == "" {
		return nil, fmt.Errorf("instacart endpoint is empty")
	}

	payload := rpcRequest{
		JSONRPC: "2.0",
		Method:  "tools/call",
		ID:      fmt.Sprintf("mealplan-%d", time.Now().UnixNano()),
		Params: rpcParams{
			Name:      toolName,
			Arguments: args,
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal rpc payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("instacart returned %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}

	var rpcResp rpcResponse
	if err := json.Unmarshal(respBody, &rpcResp); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	if rpcResp.Error != nil {
		return nil, fmt.Errorf("rpc error (%d): %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}

	return rpcResp.Result, nil
}

func extractURL(data map[string]any) string {
	if len(data) == 0 {
		return ""
	}

	// First try direct url-like keys.
	keys := []string{"url", "share_url", "shareUrl", "shopping_list_url", "shoppingListUrl"}
	for _, key := range keys {
		if v, ok := data[key].(string); ok && strings.HasPrefix(v, "http") {
			return v
		}
	}

	// Fallback: scan entire JSON blob for the first URL.
	b, err := json.Marshal(data)
	if err != nil {
		return ""
	}
	re := regexp.MustCompile(`https?://[^\s\"']+`)
	return re.FindString(string(b))
}
