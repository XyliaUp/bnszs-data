package game

import (
	"bnszs-data/models"
)

// ItemStageNumber 模型
type ItemStageNumber struct {
	models.Record
	StageNumber      int32 `bns:"stage-number;key:true;required:true" json:"stage-number" xml:"stage-number,attr"`
	StageNumberName  string `bns:"stage-number-name;max:0" json:"stage-number-name" xml:"stage-number-name,attr"`
}

// 指定表名
func (ItemStageNumber) TableName() string {
	return "ItemStageNumberData.xml"
}

// 指定版本
func (ItemStageNumber) TableVersion() string {
	return "1.1"
}

