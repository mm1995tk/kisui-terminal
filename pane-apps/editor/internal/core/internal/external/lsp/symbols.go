package lsp

import (
	"context"
	"encoding/json"
	"sort"

	"github.com/mm1995tk/kisui-terminal/pane-apps/editor/internal/core/internal/protocol/lspdata"
)

// DocumentSymbols returns the symbols defined in the file, in document order.
func (c *Client) DocumentSymbols(ctx context.Context, path string) ([]lspdata.Symbol, error) {
	var raw json.RawMessage
	p := map[string]any{"textDocument": map[string]any{"uri": lspdata.URI(path)}}
	if err := c.Call(ctx, "textDocument/documentSymbol", p, &raw); err != nil {
		return nil, err
	}
	return parseDocumentSymbols(raw, lspdata.URI(path)), nil
}

// WorkspaceSymbols returns the project's symbols whose names match query.
func (c *Client) WorkspaceSymbols(ctx context.Context, query string) ([]lspdata.Symbol, error) {
	var raw json.RawMessage
	if err := c.Call(ctx, "workspace/symbol", map[string]any{"query": query}, &raw); err != nil {
		return nil, err
	}
	return parseSymbolInformation(raw, ""), nil
}

type documentSymbol struct {
	Name           string            `json:"name"`
	Kind           int               `json:"kind"`
	SelectionRange lspdata.Range     `json:"selectionRange"`
	Children       []documentSymbol  `json:"children"`
	Location       *lspdata.Location `json:"location"`
}

// parseDocumentSymbols accepts both DocumentSymbol[] (nested) and
// SymbolInformation[] (flat) and returns a flat list.
func parseDocumentSymbols(raw json.RawMessage, uri string) []lspdata.Symbol {
	var list []documentSymbol
	if json.Unmarshal(raw, &list) != nil {
		return nil
	}
	if len(list) > 0 && list[0].Location != nil {
		out := parseSymbolInformation(raw, uri)
		sort.SliceStable(out, func(i, j int) bool {
			a, b := out[i].Range.Start, out[j].Range.Start
			return a.Line < b.Line || a.Line == b.Line && a.Character < b.Character
		})
		return out
	}
	var out []lspdata.Symbol
	var walk func(list []documentSymbol, container string)
	walk = func(list []documentSymbol, container string) {
		for _, d := range list {
			out = append(out, lspdata.Symbol{Name: d.Name, Kind: d.Kind, Container: container, URI: uri, Range: d.SelectionRange})
			if container != "" {
				walk(d.Children, container+"."+d.Name)
			} else {
				walk(d.Children, d.Name)
			}
		}
	}
	walk(list, "")
	return out
}

// parseSymbolInformation reads SymbolInformation[] and WorkspaceSymbol[]
// (whose location may lack a range). uri is used when an entry has none.
func parseSymbolInformation(raw json.RawMessage, uri string) []lspdata.Symbol {
	var list []struct {
		Name          string `json:"name"`
		Kind          int    `json:"kind"`
		ContainerName string `json:"containerName"`
		Location      struct {
			URI   string        `json:"uri"`
			Range lspdata.Range `json:"range"`
		} `json:"location"`
	}
	if json.Unmarshal(raw, &list) != nil {
		return nil
	}
	out := make([]lspdata.Symbol, 0, len(list))
	for _, s := range list {
		u := s.Location.URI
		if u == "" {
			u = uri
		}
		out = append(out, lspdata.Symbol{Name: s.Name, Kind: s.Kind, Container: s.ContainerName, URI: u, Range: s.Location.Range})
	}
	return out
}
