package core

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"time"

	"clashgo/internal/model"
)

type Client struct {
	base, secret string
	client       *http.Client
}

func NewClient(addr, secret string) *Client {
	return &Client{"http://" + addr, secret, &http.Client{Timeout: 8 * time.Second, Transport: &http.Transport{Proxy: nil}}}
}

func (c *Client) Request(ctx context.Context, method, path string, body, out any) error {
	var b bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&b).Encode(body); err != nil {
			return err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, &b)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.secret)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("内核 API %s：HTTP %d", path, resp.StatusCode)
	}
	if out != nil {
		return json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(out)
	}
	return nil
}

func (c *Client) Groups(ctx context.Context) ([]model.ProxyGroup, error) {
	var result struct {
		Proxies map[string]model.ProxyGroup `json:"proxies"`
	}
	if err := c.Request(ctx, "GET", "/proxies", nil, &result); err != nil {
		return nil, err
	}
	groups := []model.ProxyGroup{}
	for name, g := range result.Proxies {
		if len(g.All) > 0 {
			g.Name = name
			groups = append(groups, g)
		}
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].Name < groups[j].Name })
	return groups, nil
}

func (c *Client) SelectNode(ctx context.Context, group, node string) error {
	return c.Request(ctx, "PUT", "/proxies/"+url.PathEscape(group), map[string]string{"name": node}, nil)
}
