// nolint:revive
// Package server server
package server

import (
	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"github.com/google/wire"
	pb "github.com/zhixingdx/demo/backend/api/edu/course/v1"
	"github.com/zhixingdx/demo/backend/edu/course/internal/lang"
	"github.com/zhixingdx/demo/backend/edu/course/internal/service"
	"github.com/zhixingdx/oipivot-api/config"
	log "github.com/zhixingdx/oipivot/backend/pkg/logger/kratoslog"
	"github.com/zhixingdx/oipivot/backend/pkg/middleware/auth"
	"github.com/zhixingdx/oipivot/backend/pkg/middleware/validate"
	"github.com/zhixingdx/oipivot/backend/pkg/server"
)

// ProviderSet is server providers.
var ProviderSet = wire.NewSet(NewDepsInit, NewGRPCServer, NewHTTPServer)

// NewGRPCServer new a gRPC server.
func NewGRPCServer(
	conf *config.Config,
	manage *service.EduCourseManageService,
	portal *service.EduCoursePortalService,
	managePlus *service.EduCourseManagePlusService,
	portalPlus *service.EduCoursePortalPlusService,
	lang *lang.Lang,
	logger log.Logger,
) *grpc.Server {
	validateMiddleware := validate.ProtoValidate(validate.WithCommonLang(lang.Common))
	srv := server.CreateGRPCServer(conf.Server.Grpc, logger, validateMiddleware)
	pb.RegisterEduCourseManageServer(srv, manage)
	pb.RegisterEduCoursePortalServer(srv, portal)
	pb.RegisterEduCourseManagePlusServer(srv, managePlus)
	pb.RegisterEduCoursePortalPlusServer(srv, portalPlus)
	return srv
}

// NewHTTPServer new an HTTP server.
func NewHTTPServer(
	conf *config.Config,
	manage *service.EduCourseManageService,
	portal *service.EduCoursePortalService,
	managePlus *service.EduCourseManagePlusService,
	portalPlus *service.EduCoursePortalPlusService,
	lang *lang.Lang,
	logger log.Logger,
) []*http.Server {
	if conf == nil || conf.Server == nil {
		return nil
	}
	servers := []*http.Server{}
	validateMiddleware := validate.ProtoValidate(validate.WithCommonLang(lang.Common))
	manageWhiteList := []string{"/api.edu.course.EduCourseManage/Health"}
	managePermissionWhiteList := []string{}
	managePermissionWhiteList = append(managePermissionWhiteList, ManagePublicMethods...)
	managePermissionWhiteList = append(managePermissionWhiteList, ManageMyMethods...)
	managePermissionWhiteList = append(managePermissionWhiteList, ManageAccessibleMethods...)
	manageAuthMiddleware := auth.NewAuthMiddleware(conf.ManageAuth, &auth.ListConf{
		White:           manageWhiteList,
		Gray:            []string{},
		PermissionWhite: managePermissionWhiteList,
	}, lang.Common)

	httpServer := server.CreateHTTPServer(conf.Server.HttpManage, conf.Trace, logger, validateMiddleware, manageAuthMiddleware)
	if httpServer != nil {
		// 如果启用了 http api 请打开下面的注释
		pb.RegisterEduCourseManageHTTPServer(httpServer, manage)
		// 如果启用了 plus api 请打开下面的注释
		// pb.RegisterEduCourseManagePlusHTTPServer(httpServer, managePlus)
		servers = append(servers, httpServer)
	}

	// portalWhiteList := []string{"/api.edu.course.EduCoursePortal/Health"}
	// portalPermissionWhiteList := []string{}
	// portalPermissionWhiteList = append(portalWhiteList, PortalPublicMethods...)
	// portalPermissionWhiteList = append(portalWhiteList, PortalMyMethods...)
	// portalAuthMiddleware := auth.NewAuthMiddleware(conf.PortalAuth, &auth.ListConf{
	// 	White:           portalWhiteList,
	// 	Gray:            []string{},
	// 	PermissionWhite: portalPermissionWhiteList,
	// }, lang.Common)

	portalServer := server.CreateHTTPServer(conf.Server.HttpPortal, conf.Trace, logger, validateMiddleware)
	if portalServer != nil {
		// 如果启用了 portal 请打开下面的注释
		// pb.RegisterEduCoursePortalHTTPServer(portalServer, portal)
		// 如果启用了 plus 并且 api 与 portal 相关 请打开下面的注释
		// pb.RegisterEduCoursePortalPlusHTTPServer(portalServer, portalPlus)
		servers = append(servers, portalServer)
	}

	return servers
}
