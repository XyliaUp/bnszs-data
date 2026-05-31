package game

import (
	"bnszs-data/models"
)

// Quest 模型
type Quest struct {
	models.Record
}

// 指定表名
func (Quest) TableName() string {
	return "Quest\\QuestData*.xml"
}

// 指定版本
func (Quest) TableVersion() string {
	return "11.0"
}

