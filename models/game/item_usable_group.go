package game

import (
	"bnszs-data/models"
)

// ItemUsableGroup 模型
type ItemUsableGroup struct {
	models.Record
	Alias              string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	DefaultItemUsable  bool `bns:"default_item_usable;max:0;default:n" json:"default_item_usable" xml:"default_item_usable,attr"`
	Name2              string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
}

// 指定表名
func (ItemUsableGroup) TableName() string {
	return "ItemUsableGroupData.xml"
}

// 指定版本
func (ItemUsableGroup) TableVersion() string {
	return "0.2"
}

