// nolint:revive
// Package service service
package service

import (
	"github.com/google/wire"
	pb "github.com/zhixingdx/demo/backend/api/edu/course/v1"
	"github.com/zhixingdx/demo/backend/edu/course/internal/biz"
	"github.com/zhixingdx/demo/backend/edu/course/internal/lang"
	log "github.com/zhixingdx/oipivot/backend/pkg/logger/kratoslog"
)

// ProviderSet is service providers.
var ProviderSet = wire.NewSet(NewEduCourseManageService, NewEduCoursePortalService, NewEduCourseManagePlusService, NewEduCoursePortalPlusService)

// EduCourseManageService is a greeter service.
type EduCourseManageService struct {
	pb.UnimplementedEduCourseManageServer
	lang *lang.Lang
	uc   *biz.EduCourseUsecase
	log  *log.Helper
}

// NewEduCourseManageService _.
func NewEduCourseManageService(uc *biz.EduCourseUsecase, lang *lang.Lang, logger log.Logger) *EduCourseManageService {
	return &EduCourseManageService{
		lang: lang,
		uc:   uc,
		log:  log.NewHelper(log.With(logger, "layer", "service")),
	}
}

// EduCoursePortalService _
type EduCoursePortalService struct {
	pb.UnimplementedEduCoursePortalServer
	lang *lang.Lang
	uc   *biz.EduCourseUsecase
	log  *log.Helper
}

// NewEduCoursePortalService _.
func NewEduCoursePortalService(uc *biz.EduCourseUsecase, lang *lang.Lang, logger log.Logger) *EduCoursePortalService {
	return &EduCoursePortalService{
		lang: lang,
		uc:   uc,
		log:  log.NewHelper(log.With(logger, "layer", "portal-service")),
	}
}

// EduCourseManagePlusService _
type EduCourseManagePlusService struct {
	pb.UnimplementedEduCourseManagePlusServer
	lang *lang.Lang
	uc   *biz.EduCourseUsecase
	log  *log.Helper
}

// NewEduCourseManagePlusService _.
func NewEduCourseManagePlusService(uc *biz.EduCourseUsecase, lang *lang.Lang, logger log.Logger) *EduCourseManagePlusService {
	return &EduCourseManagePlusService{
		lang: lang,
		uc:   uc,
		log:  log.NewHelper(log.With(logger, "layer", "plus-service")),
	}
}

// EduCoursePortalPlusService _
type EduCoursePortalPlusService struct {
	pb.UnimplementedEduCoursePortalPlusServer
	lang *lang.Lang
	uc   *biz.EduCourseUsecase
	log  *log.Helper
}

// NewEduCoursePortalPlusService _.
func NewEduCoursePortalPlusService(uc *biz.EduCourseUsecase, lang *lang.Lang, logger log.Logger) *EduCoursePortalPlusService {
	return &EduCoursePortalPlusService{
		lang: lang,
		uc:   uc,
		log:  log.NewHelper(log.With(logger, "layer", "portal-plus-service")),
	}
}
