package game

import (
	"bnszs-data/models"
)

// ItemGraphSeedGroup 模型
type ItemGraphSeedGroup struct {
	models.Record
	Alias  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
}

// 指定表名
func (ItemGraphSeedGroup) TableName() string {
	return "ItemGraphSeedGroupData.xml"
}

// 指定版本
func (ItemGraphSeedGroup) TableVersion() string {
	return "0.1"
}

