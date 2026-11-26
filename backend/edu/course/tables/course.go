// Package tables 定义学校可独立维护的课程。
package tables

import (
	"entgo.io/ent"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"github.com/zhixingdx/oipivot/backend/ent/ann"
	"github.com/zhixingdx/oipivot/backend/ent/mixin"
)

// Course 的备课备注供本校维护，审计更新事件只采集课程标题变更。
type Course struct{ ent.Schema }

func (Course) Annotations() []schema.Annotation {
	return []schema.Annotation{
		ann.Table{
			TableName: "课程",
			HTTPAPI:   "course",
			Audit: &ann.AuditConfig{
				ExcludeFields: []string{"teachingNotes"},
			},
		},
	}
}

func (Course) Fields() []ent.Field {
	return []ent.Field{
		field.String("title").NotEmpty().MaxLen(120).Comment("课程标题").Annotations(ann.Field{PbIndex: 2}),
		field.String("teachingNotes").NotEmpty().MaxLen(400).Comment("教师备课备注").Annotations(ann.Field{PbIndex: 3}),
	}
}

func (Course) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.SonyflakeID{},
		mixin.TenantID{},
		mixin.CreateTime{},
		mixin.UpdateTime{},
	}
}
