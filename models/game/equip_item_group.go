package game

import (
	"bnszs-data/models"
)

// EquipItemGroup 模型
type EquipItemGroup struct {
	models.Record
	Id                 int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	ItemGroupName      string `bns:"item-group-name;required:true;max:0" json:"item-group-name" xml:"item-group-name,attr"`
	ItemGroupCategory  int8 `bns:"item-group-category;required:true;min:1;max:127" json:"item-group-category" xml:"item-group-category,attr"`
}

// 指定表名
func (EquipItemGroup) TableName() string {
	return "EquipItemGroupData.xml"
}

// 指定版本
func (EquipItemGroup) TableVersion() string {
	return "1.1"
}

