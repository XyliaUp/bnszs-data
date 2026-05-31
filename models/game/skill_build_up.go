package game

import (
	"bnszs-data/models"
)

// SkillBuildUp 模型
type SkillBuildUp struct {
	models.Record
	Alias                      string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	ParentSkill3Id             int32 `bns:"parent-skill3-id;key:true;required:true;min:-2147483647" json:"parent-skill3-id" xml:"parent-skill3-id,attr"`
	MaxLevel                   int8 `bns:"max-level;required:true;max:30" json:"max-level" xml:"max-level,attr"`
	RequiredBuildUpPoint       []int8 `bns:"required-build-up-point;repeat:30;max:15;default:0" json:"required-build-up-point" xml:"required-build-up-point,attr"`
	RequiredBuildUpPointLevel  []int16 `bns:"required-build-up-point-level;repeat:30;min:-32768;max:32767" json:"required-build-up-point-level" xml:"required-build-up-point-level,attr"`
	SkillModifyInfo            []string `bns:"skill-modify-info;repeat:30;max:0" json:"skill-modify-info" xml:"skill-modify-info,attr"`
}

// 指定表名
func (SkillBuildUp) TableName() string {
	return "SkillBuildUpData.xml"
}

// 指定版本
func (SkillBuildUp) TableVersion() string {
	return "2.0"
}

