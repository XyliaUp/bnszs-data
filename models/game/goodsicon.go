package game

import (
	"bnszs-data/models"
)

// Goodsicon 模型
type Goodsicon struct {
	models.Record
	Id    int32 `bns:"id;key:true;required:true;min:1;max:200000000" json:"id" xml:"id,attr"`
	Icon  models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
}

// 指定表名
func (Goodsicon) TableName() string {
	return "GoodsiconData.xml"
}

// 指定版本
func (Goodsicon) TableVersion() string {
	return "0.1"
}

