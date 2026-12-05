package h2i

import (
	"context"
	_ "embed" // the bundled contract
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

//go:embed contract.json
var contractBytes []byte

var (
	bundledOnce sync.Once
	bundled     map[string]any
)

// BundledContract is the API description shipped with this SDK version. Do not change what it returns.
func BundledContract() map[string]any {
	bundledOnce.Do(func() {
		if err := json.Unmarshal(contractBytes, &bundled); err != nil {
			panic("davix h2i: the bundled contract is damaged: " + err.Error())
		}
	})
	return bundled
}

func (c *Client) activeContract() map[string]any {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.live != nil {
		return c.live
	}
	return BundledContract()
}

// LiveContract is the contract read by RefreshContract, else nil.
func (c *Client) LiveContract() map[string]any {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.live
}

// RefreshContract reads the server's own contract and uses it from now on.
func (c *Client) RefreshContract(ctx context.Context) (map[string]any, error) {
	answer, err := c.send(ctx, &outgoing{method: "GET", path: "/v1/contract", withoutKey: true}, c.settings(nil))
	if err != nil {
		return nil, err
	}
	contract := answer.Map()
	if _, ok := contract["endpoints"].([]any); !ok {
		return nil, configError("the live contract is malformed.")
	}
	if major, _ := contract["metadataSchemaVersion"].(float64); int(major) != schemaMajor {
		return nil, configError(fmt.Sprintf("the live contract uses metadata schema %v, which this SDK version (%s) does not understand. Upgrade the SDK.", contract["metadataSchemaVersion"], Version))
	}
	c.mu.Lock()
	c.live = contract
	c.mu.Unlock()
	return contract, nil
}

// ResetContract goes back to the bundled contract.
func (c *Client) ResetContract() {
	c.mu.Lock()
	c.live = nil
	c.mu.Unlock()
}

// Schema describes one endpoint, by id ("jobs.{id}") or by SDK name ("jobs.get").
func (c *Client) Schema(id string) (*Schema, error) {
	endpoints := asList(c.activeContract()["endpoints"])
	for _, item := range endpoints {
		if asString(asMap(item)["id"]) == id {
			return newSchema(asMap(item)), nil
		}
	}
	for _, item := range endpoints {
		sdk := asMap(asMap(item)["sdk"])
		parts := []string{}
		for _, p := range asList(sdk["namespace"]) {
			parts = append(parts, asString(p))
		}
		if strings.Join(append(parts, asString(sdk["method"])), ".") == id {
			return newSchema(asMap(item)), nil
		}
	}
	return nil, configError(fmt.Sprintf("unknown endpoint %q.", id))
}

// StaticCapabilities is what the contract guarantees (no request). An empty category gives everything.
func (c *Client) StaticCapabilities(category string) (any, error) {
	all := asMap(c.activeContract()["capabilities"])
	if category == "" {
		return all, nil
	}
	if value, ok := asMap(all["categories"])[category]; ok {
		return value, nil
	}
	return nil, configError(fmt.Sprintf("unknown category %q.", category))
}

// RuntimeCapabilities asks this server what it offers.
func (c *Client) RuntimeCapabilities(ctx context.Context) (*Response, error) {
	return c.Call(ctx, "capabilities", nil)
}

// AccountCapabilities reads the subscription, usage and account of your key.
func (c *Client) AccountCapabilities(ctx context.Context) (map[string]any, error) {
	result := map[string]any{}
	for _, name := range []string{"subscription", "usage", "account"} {
		answer, err := c.Call(ctx, name, nil)
		if err != nil {
			return nil, err
		}
		result[name] = answer.Data
	}
	return result, nil
}

// ContractSlice reads one small part of the live contract, for example ContractSlice(ctx, "contract.errors.{code}", h2i.Params{"code": c}).
func (c *Client) ContractSlice(ctx context.Context, id string, params Params) (any, error) {
	answer, err := c.Call(ctx, id, params)
	if err != nil {
		return nil, err
	}
	return answer.Data, nil
}
