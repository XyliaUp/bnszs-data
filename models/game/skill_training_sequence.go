package game

import (
	"bnszs-data/models"
)

// SkillTrainingSequence 模型
type SkillTrainingSequence struct {
	models.Record
}

// 指定表名
func (SkillTrainingSequence) TableName() string {
	return "SkillTrainingSequenceData.xml"
}

// 指定版本
func (SkillTrainingSequence) TableVersion() string {
	return "0.5"
}

