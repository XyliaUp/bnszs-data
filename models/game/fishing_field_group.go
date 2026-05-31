package game

import (
	"bnszs-data/models"
)

// FishingFieldGroup 模型
type FishingFieldGroup struct {
	models.Record
	Id                 int16 `bns:"id;key:true;required:true;min:1;max:32767" json:"id" xml:"id,attr"`
	Alias              string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name2              string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	Desc               string `bns:"desc;max:0" json:"desc" xml:"desc,attr"`
	FishingField       []string `bns:"fishing-field;repeat:10;max:0" json:"fishing-field" xml:"fishing-field,attr"`
	FishingFieldCount  int16 `bns:"fishing-field-count;min:-32768;max:32767;default:0" json:"fishing-field-count" xml:"fishing-field-count,attr"`
}

// 指定表名
func (FishingFieldGroup) TableName() string {
	return "FishingFieldGroupData.xml"
}

// 指定版本
func (FishingFieldGroup) TableVersion() string {
	return "0.1"
}

