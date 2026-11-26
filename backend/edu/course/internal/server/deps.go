// nolint:revive
// Package server deps
package server

import (
	"github.com/zhixingdx/demo/backend/edu/course/internal/workflow"
	"github.com/zhixingdx/oipivot/backend/pkg/app"
)

func NewDepsInit(_ *workflow.EduCourseWorkflow) *app.DepsInit {
	return &app.DepsInit{}
}
