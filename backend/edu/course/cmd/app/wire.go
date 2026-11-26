//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

// Package main wire
package main

import (
	"github.com/zhixingdx/demo/backend/edu/course/internal/biz"
	"github.com/zhixingdx/demo/backend/edu/course/internal/data"
	"github.com/zhixingdx/demo/backend/edu/course/internal/lang"
	"github.com/zhixingdx/demo/backend/edu/course/internal/server"
	"github.com/zhixingdx/demo/backend/edu/course/internal/service"
	"github.com/zhixingdx/demo/backend/edu/course/internal/workflow"
	"github.com/zhixingdx/public/api/config"
	"github.com/zhixingdx/public/pkg/app"
	"github.com/zhixingdx/public/pkg/cache"
	pkgdata "github.com/zhixingdx/public/pkg/data"
	pkglang "github.com/zhixingdx/public/pkg/lang"

	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
	log "github.com/zhixingdx/public/pkg/logger/kratoslog"
)

// provideCommonLang 将服务 Lang 中的公共语言包提供给 pkg/cache 工厂。
func provideCommonLang(l *lang.Lang) *pkglang.CommonLang {
	return l.Common
}

// wireApp init kratos application.
func wireApp(*config.Config, log.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(server.ProviderSet, workflow.ProviderSet, lang.ProviderSet, data.ProviderSet, biz.ProviderSet, service.ProviderSet,
		provideCommonLang,
		pkgdata.NewUniversalRedisFromConfig,
		cache.NewDataRedisCache,
		cache.NewDataSingleFlight,
		cache.NewDataTableCache,
		app.NewApp))
}
