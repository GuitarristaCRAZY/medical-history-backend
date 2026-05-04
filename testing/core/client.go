package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"time"
)

// Client cliente HTTP para GraphQL con soporte de sesión
type Client struct {
	endpoint   string
	httpClient *http.Client
	verbose    bool
}

// NewClient crea un nuevo cliente GraphQL
func NewClient(endpoint string, timeout time.Duration, verbose bool) *Client {
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	// Crear cookiejar para mantener sesión
	jar, _ := cookiejar.New(nil)

	return &Client{
		endpoint: endpoint,
		httpClient: &http.Client{
			Timeout: timeout,
			Jar:     jar,
		},
		verbose: verbose,
	}
}

// Execute ejecuta una operación GraphQL
func (c *Client) Execute(query string, variables map[string]interface{}) (*GraphQLResponse, error) {
	reqBody := GraphQLRequest{
		Query:     query,
		Variables: variables,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("error marshaling request: %w", err)
	}

	if c.verbose {
		fmt.Printf("\n📤 Request to: %s\n", c.endpoint)
		fmt.Printf("Query: %s\n", truncateString(query, 100))
		if len(variables) > 0 {
			varsJSON, _ := json.MarshalIndent(variables, "", "  ")
			fmt.Printf("Variables: %s\n", string(varsJSON))
		}
	}

	req, err := http.NewRequest("POST", c.endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error executing request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response: %w", err)
	}

	if c.verbose {
		fmt.Printf("📥 Response Status: %d\n", resp.StatusCode)
		fmt.Printf("Response Body: %s\n", truncateString(string(body), 500))
	}

	var gqlResp GraphQLResponse
	if err := json.Unmarshal(body, &gqlResp); err != nil {
		return nil, fmt.Errorf("error unmarshaling response: %w", err)
	}

	// Guardar respuesta completa en Raw
	var raw map[string]interface{}
	json.Unmarshal(body, &raw)
	gqlResp.Raw = raw

	return &gqlResp, nil
}

// truncateString trunca un string si es muy largo
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
