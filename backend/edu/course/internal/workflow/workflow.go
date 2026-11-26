// nolint:revive
// Package server server
package workflow

import (
	"github.com/google/wire"
	"github.com/zhixingdx/demo/backend/edu/course/internal/biz"
	"github.com/zhixingdx/demo/backend/edu/course/internal/lang"
	"github.com/zhixingdx/oipivot-api/config"
	log "github.com/zhixingdx/oipivot/backend/pkg/logger/kratoslog"
	"github.com/zhixingdx/oipivot/backend/pkg/workflow"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/contrib/opentelemetry"
	"go.temporal.io/sdk/interceptor"
	"go.temporal.io/sdk/worker"
)

// ProviderSet is workflow providers.
var ProviderSet = wire.NewSet(NewEduCourseWorkflow)

type EduCourseWorkflow struct {
	lang   *lang.Lang
	uc     *biz.EduCourseUsecase
	log    *log.Helper
	client *client.Client
}

func NewEduCourseWorkflow(c *config.Config, uc *biz.EduCourseUsecase, lang *lang.Lang, logger log.Logger) (*EduCourseWorkflow, func(), error) {
	if c.Workflow == nil {
		return nil, func() {}, nil
	}

	tracingInterceptor, err := opentelemetry.NewTracingInterceptor(opentelemetry.TracerOptions{})
	if err != nil {
		return nil, nil, err
	}

	log := log.NewHelper(log.With(logger, "layer", "workflow"))
	clientOpt := workflow.GetTemporalClientOptions(c)
	clientOpt.Logger = workflow.GetTemporalLogger(log)
	clientOpt.Interceptors = []interceptor.ClientInterceptor{tracingInterceptor}
	temporalClient, err := client.Dial(clientOpt)
	if err != nil {
		return nil, nil, err
	}
	flow := &EduCourseWorkflow{
		lang:   lang,
		uc:     uc,
		log:    log,
		client: &temporalClient,
	}

	cleanup := func() {
		temporalClient.Close()
	}

	name := c.Server.Name
	if name == "" {
		name = "edu-course"
	}
	workerOpt := workflow.GetTemporalWorkerOptions(name, c)
	er := worker.New(temporalClient, name, workerOpt)
	flow.AutoRegister(er)
	flow.Register(er)

	go func() {
		rErr := er.Run(worker.InterruptCh())
		if rErr != nil {
			log.Errorf("worker er.Run failed: %v", rErr)
		}
	}()

	return flow, cleanup, nil
}
