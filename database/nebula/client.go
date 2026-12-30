// Package nebula provides a bootstrap database builder for NebulaGraph.
//
// Import with blank identifier to self-register:
//
//	import _ "github.com/tx7do/go-wind-bootstrap/database/nebula"
package nebula

import (
	"context"
	"fmt"

	nebulaCrud "github.com/tx7do/go-crud/nebula"

	bootstrap "github.com/tx7do/go-wind-bootstrap"
	v1 "github.com/tx7do/go-wind-bootstrap/conf/gen/go/bootstrap/v1"
)

func init() {
	bootstrap.MustRegisterDatabaseBuilder(bootstrap.DatabaseTypeNebula, newBuilder)
}

func newBuilder(ctx context.Context, cfg *v1.Database) (any, func(), error) {
	c := cfg.GetNebula()
	if c == nil {
		return nil, nil, fmt.Errorf("nebula: config is nil")
	}

	// 常规配置字段 → 选项的映射由 protoc-gen-fieldmap 生成（mapping.spec.yaml）。
	var options []nebulaCrud.Option
	options = MapNebulaOptions(c, options)

	client, err := nebulaCrud.NewClient(options...)
	if err != nil {
		return nil, nil, fmt.Errorf("nebula: create client failed: %w", err)
	}

	cleanup := func() { client.Close() }
	return client, cleanup, nil
}
