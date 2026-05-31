package game

import (
	"bnszs-data/models"
)

// Itemrewardskillacquireroute 模型
type Itemrewardskillacquireroute struct {
	models.Record
	Id                  int16 `bns:"id;key:true;required:true;min:-32768;max:32767" json:"id" xml:"id,attr"`
	Alias               string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	MainDescription     string `bns:"main-description;max:0" json:"main-description" xml:"main-description,attr"`
	TooltipDescription  []string `bns:"tooltip-description;repeat:50;max:0" json:"tooltip-description" xml:"tooltip-description,attr"`
}

// 指定表名
func (Itemrewardskillacquireroute) TableName() string {
	return "ItemrewardskillacquirerouteData.xml"
}

// 指定版本
func (Itemrewardskillacquireroute) TableVersion() string {
	return "0.2"
}

