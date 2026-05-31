package game

import (
	"bnszs-data/models"
)

// AttractionGroup 模型
type AttractionGroup struct {
	models.Record
	Alias  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
}

// 指定表名
func (AttractionGroup) TableName() string {
	return "AttractionGroupData.xml"
}

// 指定版本
func (AttractionGroup) TableVersion() string {
	return "0.3"
}

