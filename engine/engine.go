package engine

import (
	"context"
	"encoding/json"
)

// BrowsePath navigates engine metadata trees.
type BrowsePath struct {
	Database   string `json:"database,omitempty"`
	Schema     string `json:"schema,omitempty"`
	Table      string `json:"table,omitempty"`
	Collection string `json:"collection,omitempty"`
	Index      string `json:"index,omitempty"`
	Prefix     string `json:"prefix,omitempty"`
	Bucket     string `json:"bucket,omitempty"`
	Topic      string `json:"topic,omitempty"`
	Queue      string `json:"queue,omitempty"`
	Exchange   string `json:"exchange,omitempty"`
	VHost      string `json:"vhost,omitempty"`
	Key        string `json:"key,omitempty"`
	GroupID    string `json:"group_id,omitempty"`
	// Kind selects object category when listing, e.g. "materialized_view" for Doris async MVs.
	Kind string `json:"kind,omitempty"`
}

// BrowseNode is one metadata tree node.
type BrowseNode struct {
	ID       string         `json:"id"`
	Name     string         `json:"name"`
	Kind     string         `json:"kind"`
	Leaf     bool           `json:"leaf"`
	Meta     map[string]any `json:"meta,omitempty"`
	Children []BrowseNode   `json:"children,omitempty"`
}

type BrowseResult struct {
	Nodes []BrowseNode `json:"nodes"`
}

type QueryRequest struct {
	SQL        string          `json:"sql,omitempty"`
	Command    string          `json:"command,omitempty"`
	Args       []any           `json:"args,omitempty"`
	Filter     json.RawMessage `json:"filter,omitempty"`
	Pipeline   json.RawMessage `json:"pipeline,omitempty"`
	Projection json.RawMessage `json:"projection,omitempty"`
	Sort       json.RawMessage `json:"sort,omitempty"`
	DSL        json.RawMessage `json:"dsl,omitempty"`
	Limit      int             `json:"limit,omitempty"`
	Offset     int             `json:"offset,omitempty"`
	Partition  int             `json:"partition,omitempty"`
	Database   string          `json:"database,omitempty"`
	Table      string          `json:"table,omitempty"`
	Collection string          `json:"collection,omitempty"`
	Field      string          `json:"field,omitempty"`
	Index      string          `json:"index,omitempty"`
	Topic      string          `json:"topic,omitempty"`
	Queue      string          `json:"queue,omitempty"`
	Bucket     string          `json:"bucket,omitempty"`
	Key        string          `json:"key,omitempty"`
	GroupID    string          `json:"group_id,omitempty"`
}

type QueryResult struct {
	Columns []string         `json:"columns,omitempty"`
	Rows    [][]any          `json:"rows,omitempty"`
	Docs    []map[string]any `json:"docs,omitempty"`
	Raw     any              `json:"raw,omitempty"`
	Limit   int              `json:"limit,omitempty"`
	Offset  int              `json:"offset,omitempty"`
	HasMore bool             `json:"has_more,omitempty"`
	Message string           `json:"message,omitempty"`
}

type MutateRequest struct {
	Op          string          `json:"op"`
	SQL         string          `json:"sql,omitempty"`
	Key         string          `json:"key,omitempty"`
	Value       any             `json:"value,omitempty"`
	Database    string          `json:"database,omitempty"`
	Table       string          `json:"table,omitempty"`
	Collection  string          `json:"collection,omitempty"`
	Index       string          `json:"index,omitempty"`
	DocID       string          `json:"doc_id,omitempty"`
	Document    json.RawMessage `json:"document,omitempty"`
	Filter      json.RawMessage `json:"filter,omitempty"`
	Topic       string          `json:"topic,omitempty"`
	Queue       string          `json:"queue,omitempty"`
	Exchange    string          `json:"exchange,omitempty"`
	Bucket      string          `json:"bucket,omitempty"`
	Body        string          `json:"body,omitempty"`
	ContentType string          `json:"content_type,omitempty"`
	GroupID     string          `json:"group_id,omitempty"`
	Partition   int             `json:"partition,omitempty"`
}

type MutateResult struct {
	Affected int64  `json:"affected"`
	Message  string `json:"message,omitempty"`
	Raw      any    `json:"raw,omitempty"`
}

// Engine is the unified adapter interface.
type Engine interface {
	Name() string
	Type() string
	Info() map[string]any
	Health(ctx context.Context) error
	Browse(ctx context.Context, path BrowsePath) (*BrowseResult, error)
	Query(ctx context.Context, req QueryRequest) (*QueryResult, error)
	Mutate(ctx context.Context, req MutateRequest) (*MutateResult, error)
	Close() error
}

func defaultLimit(n int) int {
	if n <= 0 {
		return 100
	}
	if n > 1000 {
		return 1000
	}
	return n
}
