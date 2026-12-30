// Package meilisearch provides a bootstrap database builder for Meilisearch.
//
// Import with blank identifier to self-register:
//
//	import _ "github.com/tx7do/go-wind-bootstrap/database/meilisearch"
package meilisearch

import (
	"context"
	"fmt"

	meilisearchCrud "github.com/tx7do/go-crud/meilisearch"

	bootstrap "github.com/tx7do/go-wind-bootstrap"
	v1 "github.com/tx7do/go-wind-bootstrap/conf/gen/go/bootstrap/v1"
)

func init() {
	bootstrap.MustRegisterDatabaseBuilder(bootstrap.DatabaseTypeMeilisearch, newBuilder)
}

func newBuilder(ctx context.Context, cfg *v1.Database) (any, func(), error) {
	c := cfg.GetMeilisearch()
	if c == nil {
		return nil, nil, fmt.Errorf("meilisearch: config is nil")
	}

	// 常规配置字段 → 选项的映射由 protoc-gen-fieldmap 生成（mapping.spec.yaml）。
	var options []meilisearchCrud.Option
	options = MapMeilisearchOptions(c, options)

	// wait_for_write 为 optional bool，需区分未设置与显式 false（默认 true）。
	if c.WaitForWrite != nil {
		options = append(options, meilisearchCrud.WithWaitForWrite(c.GetWaitForWrite()))
	}

	client, err := meilisearchCrud.NewClient(options...)
	if err != nil {
		return nil, nil, fmt.Errorf("meilisearch: create client failed: %w", err)
	}

	cleanup := func() { client.Close() }
	return client, cleanup, nil
}
