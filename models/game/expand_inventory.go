package game

import (
	"bnszs-data/models"
)

// ExpandInventory 模型
type ExpandInventory struct {
	models.Record
	InventoryType         ExpandInventoryInventoryType `bns:"inventory-type;key:true;required:true;max:0" json:"inventory-type" xml:"inventory-type,attr"`
	InventorySize         int16 `bns:"inventory-size;key:true;required:true;max:192" json:"inventory-size" xml:"inventory-size,attr"`
	Level                 int8 `bns:"level;required:true;min:1;max:100" json:"level" xml:"level,attr"`
	DesirableExpandLevel  int8 `bns:"desirable-expand-level;min:1;max:100;default:1" json:"desirable-expand-level" xml:"desirable-expand-level,attr"`
	Money                 int32 `bns:"money;required:true;min:-2147483647" json:"money" xml:"money,attr"`
	ChargeType            ExpandInventoryChargeType `bns:"charge-type;max:0;default:item-or-money" json:"charge-type" xml:"charge-type,attr"`
	ExpandSize            int8 `bns:"expand-size;min:1;max:8;default:8" json:"expand-size" xml:"expand-size,attr"`
	RequiredItem          string `bns:"required-item;max:0" json:"required-item" xml:"required-item,attr"`
	RequiredItemCount     int8 `bns:"required-item-count;min:-128;max:127;default:1" json:"required-item-count" xml:"required-item-count,attr"`
}

// 指定表名
func (ExpandInventory) TableName() string {
	return "ExpandInventoryData.xml"
}

// 指定版本
func (ExpandInventory) TableVersion() string {
	return "3.0"
}


// ExpandInventoryInventoryType 枚举类型定义
type ExpandInventoryInventoryType string

const (
	ExpandInventoryInventoryType_INVENTORY ExpandInventoryInventoryType = "inventory"
	ExpandInventoryInventoryType_DEPOSITORY ExpandInventoryInventoryType = "depository"
	ExpandInventoryInventoryType_DEPOSITORY_2 ExpandInventoryInventoryType = "depository-2"
	ExpandInventoryInventoryType_WARDROBE ExpandInventoryInventoryType = "wardrobe"
	ExpandInventoryInventoryType_PREMIUM_DEPOSITORY ExpandInventoryInventoryType = "premium-depository"
)

func (t *ExpandInventoryInventoryType) UnmarshalText(text []byte) error {
	*t = ExpandInventoryInventoryType(string(text))
	return nil
}


// ExpandInventoryChargeType 枚举类型定义
type ExpandInventoryChargeType string

const (
	ExpandInventoryChargeType_ITEM ExpandInventoryChargeType = "item"
	ExpandInventoryChargeType_MONEY ExpandInventoryChargeType = "money"
	ExpandInventoryChargeType_ITEM_OR_MONEY ExpandInventoryChargeType = "item-or-money"
)

func (t *ExpandInventoryChargeType) UnmarshalText(text []byte) error {
	*t = ExpandInventoryChargeType(string(text))
	return nil
}

