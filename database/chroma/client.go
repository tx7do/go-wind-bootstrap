// Package chroma provides a bootstrap database builder for Chroma.
//
// Import with blank identifier to self-register:
//
//	import _ "github.com/tx7do/go-wind-bootstrap/database/chroma"
package chroma

import (
	"context"
	"fmt"

	chromaCrud "github.com/tx7do/go-crud/chroma"

	bootstrap "github.com/tx7do/go-wind-bootstrap"
	v1 "github.com/tx7do/go-wind-bootstrap/conf/gen/go/bootstrap/v1"
)

func init() {
	bootstrap.MustRegisterDatabaseBuilder(bootstrap.DatabaseTypeChroma, newBuilder)
}

func newBuilder(ctx context.Context, cfg *v1.Database) (any, func(), error) {
	c := cfg.GetChroma()
	if c == nil {
		return nil, nil, fmt.Errorf("chroma: config is nil")
	}

	// 常规配置字段 → 选项的映射由 protoc-gen-fieldmap 生成（mapping.spec.yaml）。
	var options []chromaCrud.Option
	options = MapChromaOptions(c, options)

	client, err := chromaCrud.NewClient(options...)
	if err != nil {
		return nil, nil, fmt.Errorf("chroma: create client failed: %w", err)
	}

	cleanup := func() { client.Close() }
	return client, cleanup, nil
}
