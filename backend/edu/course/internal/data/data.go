// Package data data
package data

import (
	"context"

	"github.com/redis/go-redis/v9"
	log "github.com/zhixingdx/oipivot/backend/pkg/logger/kratoslog"
	"golang.org/x/sync/singleflight"

	"github.com/google/wire"
	"github.com/zhixingdx/demo/backend/edu/course/internal/biz"
	"github.com/zhixingdx/demo/backend/edu/course/internal/data/ent"
	"github.com/zhixingdx/demo/backend/edu/course/internal/data/ent/migrate"
	"github.com/zhixingdx/demo/backend/edu/course/internal/lang"
	"github.com/zhixingdx/oipivot-api/config"
	"github.com/zhixingdx/oipivot/backend/ent/driver/my"
	"github.com/zhixingdx/oipivot/backend/ent/driver/pg"
	"github.com/zhixingdx/oipivot/backend/ent/table"
	"github.com/zhixingdx/oipivot/backend/pkg/cache"

	"github.com/zhixingdx/oipivot/backend/pkg/audit"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewEntClient, NewEduCourseDataRepo, NewEduCourseRepo, NewEduCoursePlusRepo)

// Data .
type Data struct {
	lang         *lang.Lang
	conf         *config.Data
	db           *ent.Client
	rdb          redis.UniversalClient
	cache        cache.Cache
	tableCache   *cache.Table
	errHandler   *EntHandler
	singleFlight *singleflight.Group

	auditRuntime *audit.Runtime
}

// NewData 组装数据层依赖并统一回收客户端资源。
func NewData(c *config.Config, lang *lang.Lang, entClient *ent.Client, logger log.Logger, rdb redis.UniversalClient, redisCache cache.Cache, tableCache *cache.Table, singleFlight *singleflight.Group) (*Data, func(), error) {
	if c.Data.Secret == "" {
		panic("配置文件中 data 缺少 secret 配置")
	}

	errHandler := NewEntHandler(lang, logger)
	auditRuntime, err := NewGeneratedAuditRuntime(c, logger)
	if err != nil {
		return nil, nil, err
	}

	cleanup := func() {
		auditRuntime.Close()
		entClient.Close()
		rdb.Close()
	}

	return &Data{
		lang:         lang,
		conf:         c.Data,
		db:           entClient,
		rdb:          rdb,
		cache:        redisCache,
		tableCache:   tableCache,
		errHandler:   errHandler,
		singleFlight: singleFlight,

		auditRuntime: auditRuntime,
	}, cleanup, nil
}

// EduCourseRepo _
type EduCourseRepo struct {
	log  *log.Helper
	data *Data

	auditRuntime *audit.Runtime
}

// NewEduCourseDataRepo 在其他写入 Hook 前注册审计并校验基础依赖。
func NewEduCourseDataRepo(data *Data, logger log.Logger) (*EduCourseRepo, error) {
	repo := &EduCourseRepo{data: data, log: log.NewHelper(log.With(logger, "layer", "data"))}
	if err := repo.ConfigureAudit(data.auditRuntime); err != nil {
		return nil, err
	}

	return repo, nil
}

// NewEduCourseRepo .
func NewEduCourseRepo(repo *EduCourseRepo) biz.EduCourseRepo {
	useHooks(repo)
	return repo
}

// EduCoursePlusRepo _
type EduCoursePlusRepo struct {
	repo *EduCourseRepo
	log  *log.Helper
	data *Data
}

// NewEduCoursePlusRepo .
func NewEduCoursePlusRepo(repo *EduCourseRepo, data *Data, logger log.Logger) biz.EduCoursePlusRepo {
	return &EduCoursePlusRepo{
		repo: repo,
		data: data,
		log:  log.NewHelper(log.With(logger, "layer", "plus-data")),
	}
}

// NewEntClient 创建 Ent 连接
func NewEntClient(c *config.Config) *ent.Client {
	client := &ent.Client{}
	if c.Data.Database.Driver == "postgres" {
		client = ent.NewClient(ent.Driver(pg.GetPostgreSQLDriver(c.Data.Database)))
	} else {
		client = ent.NewClient(ent.Driver(my.GetMySQLDriver(c.Data.Database)))
	}
	if !c.Data.NoCreateSchema {
		if err := client.Schema.Create(
			context.Background(),
			table.MigrateOptions(c.Data.Database.Driver, migrate.WithForeignKeys(false))...,
		); err != nil {
			log.Fatalf("failed creating schema resources: %v", err)
		}
		autoIndex(client)
	}
	return client
}
