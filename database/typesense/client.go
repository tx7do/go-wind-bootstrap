// Package typesense provides a bootstrap database builder for Typesense.
//
// Import with blank identifier to self-register:
//
//	import _ "github.com/tx7do/go-wind-bootstrap/database/typesense"
package typesense

import (
	"context"
	"fmt"

	typesenseCrud "github.com/tx7do/go-crud/typesense"

	bootstrap "github.com/tx7do/go-wind-bootstrap"
	v1 "github.com/tx7do/go-wind-bootstrap/conf/gen/go/bootstrap/v1"
)

func init() {
	bootstrap.MustRegisterDatabaseBuilder(bootstrap.DatabaseTypeTypesense, newBuilder)
}

func newBuilder(ctx context.Context, cfg *v1.Database) (any, func(), error) {
	c := cfg.GetTypesense()
	if c == nil {
		return nil, nil, fmt.Errorf("typesense: config is nil")
	}

	// 常规配置字段 → 选项的映射由 protoc-gen-fieldmap 生成（mapping.spec.yaml）。
	var options []typesenseCrud.Option
	options = MapTypesenseOptions(c, options)

	// 多节点列表与单节点地址互斥，优先使用 nodes。
	if len(c.GetNodes()) > 0 {
		options = append(options, typesenseCrud.WithNodes(c.GetNodes()))
	} else if c.GetHost() != "" {
		options = append(options, typesenseCrud.WithHost(c.GetHost()))
	}

	client, err := typesenseCrud.NewClient(options...)
	if err != nil {
		return nil, nil, fmt.Errorf("typesense: create client failed: %w", err)
	}

	cleanup := func() { client.Close() }
	return client, cleanup, nil
}
