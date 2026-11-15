package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Strict MCP clients (the TypeScript SDK behind Claude Code and the MCP Inspector) require every
// property schema inside a tool's inputSchema and outputSchema to be a JSON object. JSON Schema also
// allows the boolean `true`, which is exactly what an empty schema for a Go `any` is serialised as,
// and such a client then refuses the whole tool list. Found by running the MCP Inspector against
// runtide-mcp; this keeps it from coming back.
func TestToolSchemasAreAcceptableToStrictClients(t *testing.T) {
	cs, _ := connect(t, "sensitive")
	res, err := cs.ListTools(context.Background(), nil)
	require.NoError(t, err)
	require.NotEmpty(t, res.Tools)
	for _, tool := range res.Tools {
		raw, err := json.Marshal(tool)
		require.NoError(t, err)
		var generic map[string]any
		require.NoError(t, json.Unmarshal(raw, &generic))
		for _, key := range []string{"inputSchema", "outputSchema"} {
			schema, ok := generic[key]
			if !ok || schema == nil {
				continue
			}
			obj, ok := schema.(map[string]any)
			require.Truef(t, ok, "%s.%s must be an object schema, got %T", tool.Name, key, schema)
			assert.Equalf(t, "object", obj["type"], "%s.%s must describe an object", tool.Name, key)
			for _, problem := range booleanPropertySchemas(obj, tool.Name+"."+key) {
				assert.Fail(t, "boolean property schema", problem)
			}
		}
	}
}

// booleanPropertySchemas walks a schema and reports every entry of a "properties" map that is not a JSON object.
func booleanPropertySchemas(node any, path string) []string {
	var out []string
	switch n := node.(type) {
	case map[string]any:
		if props, ok := n["properties"].(map[string]any); ok {
			for name, sub := range props {
				if _, isObj := sub.(map[string]any); !isObj {
					out = append(out, fmt.Sprintf("%s.properties.%s is %v, not an object schema", path, name, sub))
				}
			}
		}
		for k, v := range n {
			out = append(out, booleanPropertySchemas(v, path+"."+k)...)
		}
	case []any:
		for i, v := range n {
			out = append(out, booleanPropertySchemas(v, fmt.Sprintf("%s[%d]", path, i))...)
		}
	}
	return out
}
