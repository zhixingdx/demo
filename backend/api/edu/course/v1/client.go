// Package course client
package course

import "github.com/zhixingdx/oipivot-api/rpcclient"

// GetRPC 获取 RPC 客户端
func GetRPC(endpoint string) EduCourseManageClient {
	return NewEduCourseManageClient(rpcclient.Connect(endpoint))
}

// GetPlusRPC 获取 PlusRPC 客户端
func GetPlusRPC(endpoint string) EduCourseManagePlusClient {
	return NewEduCourseManagePlusClient(rpcclient.Connect(endpoint))
}

// GetPortalRPC 获取 PortalRPC 客户端
func GetPortalRPC(endpoint string) EduCoursePortalClient {
	return NewEduCoursePortalClient(rpcclient.Connect(endpoint))
}

// GetPortalPlusRPC 获取 PortalPlusRPC 客户端
func GetPortalPlusRPC(endpoint string) EduCoursePortalPlusClient {
	return NewEduCoursePortalPlusClient(rpcclient.Connect(endpoint))
}
