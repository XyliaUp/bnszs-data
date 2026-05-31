package game

import (
	"bnszs-data/models"
)

// SkillInheritance 模型
type SkillInheritance struct {
	models.Record
	SkillId        int32 `bns:"skill-id;key:true;required:true;min:-2147483647" json:"skill-id" xml:"skill-id,attr"`
	ParentSkillId  int32 `bns:"parent-skill-id;required:true;min:-2147483647" json:"parent-skill-id" xml:"parent-skill-id,attr"`
}

// 指定表名
func (SkillInheritance) TableName() string {
	return "SkillInheritanceData.xml"
}

// 指定版本
func (SkillInheritance) TableVersion() string {
	return "0.4"
}

