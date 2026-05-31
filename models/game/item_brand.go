package game

import (
	"bnszs-data/models"
)

// ItemBrand 模型
type ItemBrand struct {
	models.Record
	Id                  int32 `bns:"id;key:true;required:true;min:-2147483647" json:"id" xml:"id,attr"`
	Alias               string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	TransformItemByJob  []int64 `bns:"transform-item-by-job;repeat:17;min:-9223372036854775807;max:9223372036854775807" json:"transform-item-by-job" xml:"transform-item-by-job,attr"`
}

// 指定表名
func (ItemBrand) TableName() string {
	return "ItemBrandData.xml"
}

// 指定版本
func (ItemBrand) TableVersion() string {
	return "2.0"
}

