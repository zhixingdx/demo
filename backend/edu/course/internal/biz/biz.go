// Package biz Usecase
package biz

import (
	"github.com/google/wire"
	"github.com/zhixingdx/demo/backend/edu/course/internal/conf"
	"github.com/zhixingdx/demo/backend/edu/course/internal/lang"
	"github.com/zhixingdx/oipivot-api/config"
	log "github.com/zhixingdx/oipivot/backend/pkg/logger/kratoslog"
)

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(NewEduCourseUsecase)

// EduCourseUsecase is a EduCourse usecase.
type EduCourseUsecase struct {
	lang         *lang.Lang
	repo         EduCourseRepo
	plusRepo     EduCoursePlusRepo
	log          *log.Helper
	CustomConfig *conf.CustomConfig
}

// NewEduCourseUsecase new a EduCourse usecase.
func NewEduCourseUsecase(c *config.Config, lang *lang.Lang, repo EduCourseRepo, plusRepo EduCoursePlusRepo, logger log.Logger) *EduCourseUsecase {
	return &EduCourseUsecase{
		lang:         lang,
		repo:         repo,
		plusRepo:     plusRepo,
		log:          log.NewHelper(log.With(logger, "layer", "biz")),
		CustomConfig: conf.GetExtra(c.Extra),
	}
}
