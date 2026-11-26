// 使用业务项目自己的客户端，以受信内网调用方身份验证课程隔离。
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	pb "github.com/zhixingdx/demo/backend/api/edu/course/v1"
	"github.com/zhixingdx/oipivot/backend/pkg/middleware/meta"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("用法: smoke host:port")
	}
	conn, err := grpc.NewClient(os.Args[1], grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	client := pb.NewEduCourseManageClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	a := metadata.AppendToOutgoingContext(ctx, meta.TenantIDHeader, "school-a")
	b := metadata.AppendToOutgoingContext(ctx, meta.TenantIDHeader, "school-b")
	req := &pb.AddCourseRequest{Title: fmt.Sprintf("course-%d", time.Now().UnixNano()), TeachingNotes: "demo-private-teaching-notes"}
	if _, err := client.AddCourse(ctx, req, grpc.WaitForReady(true)); status.Code(err) != codes.InvalidArgument {
		log.Fatalf("缺租户写入应被拒绝，收到 %v", err)
	}
	row, err := client.AddCourse(a, req)
	if err != nil {
		log.Fatal(err)
	}
	key := &pb.OneCourseRequest{Id: row.GetId()}
	saved, err := client.DetailCourse(a, key)
	if err != nil || key.Id == "" || saved.GetTitle() != req.Title || saved.GetTeachingNotes() != req.TeachingNotes {
		log.Fatalf("课程读取不符: id=%s err=%v", key.Id, err)
	}
	if other, err := client.DetailCourse(b, key); status.Code(err) != codes.NotFound || other.GetId() != "" {
		log.Fatalf("跨租户读取应返回 NotFound，收到 %v", err)
	}
	title, teachingNotes := req.Title+"-revised", req.TeachingNotes+"-edited"
	edited, err := client.EditCourse(a, &pb.EditCourseRequest{Id: key.Id, Title: &title, TeachingNotes: &teachingNotes})
	if err != nil || edited.GetTitle() != title || edited.GetTeachingNotes() != teachingNotes {
		log.Fatalf("更新课程失败: id=%s err=%v", key.Id, err)
	}
	fmt.Println(key.Id)
}
