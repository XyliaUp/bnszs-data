package game

import (
	"bnszs-data/models"
)

// SeasonContents 模型
type SeasonContents struct {
	models.Record
}

// 指定表名
func (SeasonContents) TableName() string {
	return "SeasonContentsData.xml"
}

// 指定版本
func (SeasonContents) TableVersion() string {
	return "0.13"
}

