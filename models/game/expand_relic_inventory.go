package game

import (
	"bnszs-data/models"
)

// ExpandRelicInventory 模型
type ExpandRelicInventory struct {
	models.Record
	InventorySize      int8 `bns:"inventory-size;key:true;required:true;max:80" json:"inventory-size" xml:"inventory-size,attr"`
	Money              int32 `bns:"money;default:0" json:"money" xml:"money,attr"`
	RequiredItem       []string `bns:"required-item;repeat:4;max:0" json:"required-item" xml:"required-item,attr"`
	RequiredItemCount  []int8 `bns:"required-item-count;repeat:4;min:-128;max:127;default:1" json:"required-item-count" xml:"required-item-count,attr"`
}

// 指定表名
func (ExpandRelicInventory) TableName() string {
	return "ExpandRelicInventoryData.xml"
}

// 指定版本
func (ExpandRelicInventory) TableVersion() string {
	return "1.0"
}

