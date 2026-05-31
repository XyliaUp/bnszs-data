package game

import (
	"bnszs-data/models"
)

// SkillModifyInfoGroup 模型
type SkillModifyInfoGroup struct {
	models.Record
	Alias            string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	JobStyle         SkillModifyInfoGroupJobStyle `bns:"job-style;max:0;default:base-1" json:"job-style" xml:"job-style,attr"`
	SkillModifyInfo  []string `bns:"skill-modify-info;repeat:4;max:0" json:"skill-modify-info" xml:"skill-modify-info,attr"`
}

// 指定表名
func (SkillModifyInfoGroup) TableName() string {
	return "SkillModifyInfoGroupData.xml"
}

// 指定版本
func (SkillModifyInfoGroup) TableVersion() string {
	return "0.4"
}


// SkillModifyInfoGroupJobStyle 枚举类型定义
type SkillModifyInfoGroupJobStyle string

const (
	SkillModifyInfoGroupJobStyle_BASE_1 SkillModifyInfoGroupJobStyle = "base-1"
	SkillModifyInfoGroupJobStyle_BASE_2 SkillModifyInfoGroupJobStyle = "base-2"
	SkillModifyInfoGroupJobStyle_BASE_3 SkillModifyInfoGroupJobStyle = "base-3"
	SkillModifyInfoGroupJobStyle_BASE_4 SkillModifyInfoGroupJobStyle = "base-4"
	SkillModifyInfoGroupJobStyle_BASE_5 SkillModifyInfoGroupJobStyle = "base-5"
	SkillModifyInfoGroupJobStyle_ADVANCED_1 SkillModifyInfoGroupJobStyle = "advanced-1"
	SkillModifyInfoGroupJobStyle_ADVANCED_2 SkillModifyInfoGroupJobStyle = "advanced-2"
	SkillModifyInfoGroupJobStyle_ADVANCED_3 SkillModifyInfoGroupJobStyle = "advanced-3"
	SkillModifyInfoGroupJobStyle_ADVANCED_4 SkillModifyInfoGroupJobStyle = "advanced-4"
	SkillModifyInfoGroupJobStyle_ADVANCED_5 SkillModifyInfoGroupJobStyle = "advanced-5"
)

func (t *SkillModifyInfoGroupJobStyle) UnmarshalText(text []byte) error {
	*t = SkillModifyInfoGroupJobStyle(string(text))
	return nil
}

