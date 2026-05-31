package game

import (
	"bnszs-data/models"
)

// Contextscript 模型
type Contextscript struct {
	models.Record
}

// 指定表名
func (Contextscript) TableName() string {
	return "Skill3_ContextScriptData*.xml"
}

// 指定版本
func (Contextscript) TableVersion() string {
	return "0.50"
}

