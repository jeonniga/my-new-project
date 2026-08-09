package ollama

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type Client struct {
	Base  string
	Model string
	HTTP  *http.Client
}

func New(base string) *Client {
	if strings.TrimSpace(base) == "" {
		base = "http://127.0.0.1:11434"
	}
	base = strings.TrimRight(base, "/")
	return &Client{
		Base:  base,
		Model: strings.TrimSpace(os.Getenv("OLLAMA_MODEL")),
		HTTP:  &http.Client{Timeout: 5 * time.Minute},
	}
}

func (c *Client) ListModels() ([]string, error) {
	resp, err := c.HTTP.Get(c.Base + "/api/tags")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var body struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(body.Models))
	for _, m := range body.Models {
		if m.Name != "" {
			out = append(out, m.Name)
		}
	}
	return out, nil
}

func (c *Client) Chat(model, system, user string) (string, error) {
	if model == "" {
		model = c.Model
	}
	if model == "" {
		models, err := c.ListModels()
		if err != nil {
			return "", err
		}
		if len(models) == 0 {
			return "", fmt.Errorf("no ollama models available")
		}
		model = models[0]
	}
	payload := map[string]any{
		"model":  model,
		"stream": false,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": user},
		},
	}
	raw, _ := json.Marshal(payload)
	resp, err := c.HTTP.Post(c.Base+"/api/chat", "application/json", bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("ollama %s: %s", resp.Status, string(b))
	}
	var out struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.Message.Content), nil
}
