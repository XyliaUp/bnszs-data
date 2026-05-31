package game

import (
	"bnszs-data/models"
)

// Constellation 模型
type Constellation struct {
	models.Record
	Id           int16 `bns:"id;key:true;required:true;min:1;max:32767" json:"id" xml:"id,attr"`
	Alias        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name         string `bns:"name;required:true;max:0" json:"name" xml:"name,attr"`
	Description  string `bns:"description;max:0" json:"description" xml:"description,attr"`
	StarCount    int8 `bns:"star-count;required:true;min:1;max:127" json:"star-count" xml:"star-count,attr"`
	WidgetName   string `bns:"widget-name;max:50" json:"widget-name" xml:"widget-name,attr"`
	SlotIndex    int8 `bns:"slot-index;min:-128;max:127;default:0" json:"slot-index" xml:"slot-index,attr"`
}

// 指定表名
func (Constellation) TableName() string {
	return "ConstellationData.xml"
}

// 指定版本
func (Constellation) TableVersion() string {
	return "2.3"
}

