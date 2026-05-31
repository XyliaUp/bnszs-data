package game

import (
	"bnszs-data/models"
)

// Zonechannelchange 模型
type Zonechannelchange struct {
	models.Record
	Zone   int32 `bns:"zone;key:true;required:true;min:-2147483647" json:"zone" xml:"zone,attr"`
	Price  int32 `bns:"price;max:1000000;default:0" json:"price" xml:"price,attr"`
}

// 指定表名
func (Zonechannelchange) TableName() string {
	return "ZonechannelchangeData.xml"
}

// 指定版本
func (Zonechannelchange) TableVersion() string {
	return "1.0"
}

