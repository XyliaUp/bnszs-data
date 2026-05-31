package game

import (
	"bnszs-data/models"
)

// IngameShopItem 模型
type IngameShopItem struct {
	models.Record
	Id               int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias            string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	IngameShopTabId  int32 `bns:"ingame-shop-tab-id;required:true;min:-2147483647" json:"ingame-shop-tab-id" xml:"ingame-shop-tab-id,attr"`
	Item             string `bns:"item;required:true;max:0" json:"item" xml:"item,attr"`
	ItemCount        int16 `bns:"item-count;min:-32768;max:32767;default:0" json:"item-count" xml:"item-count,attr"`
	CostType         IngameShopItemCostType `bns:"cost-type;required:true;max:0" json:"cost-type" xml:"cost-type,attr"`
	ItemCost         int32 `bns:"item-cost;min:-2147483647;default:0" json:"item-cost" xml:"item-cost,attr"`
	Level            int8 `bns:"level;max:2100000000;default:0" json:"level" xml:"level,attr"`
	MasteryLevel     int8 `bns:"mastery-level;max:2100000000;default:0" json:"mastery-level" xml:"mastery-level,attr"`
	ContentQuota     string `bns:"content-quota;max:0" json:"content-quota" xml:"content-quota,attr"`
}

// 指定表名
func (IngameShopItem) TableName() string {
	return "IngameShopItemData.xml"
}

// 指定版本
func (IngameShopItem) TableVersion() string {
	return "1.0"
}


// IngameShopItemCostType 枚举类型定义
type IngameShopItemCostType string

const (
	IngameShopItemCostType_NONE IngameShopItemCostType = "none"
	IngameShopItemCostType_RED_STONE IngameShopItemCostType = "red-stone"
)

func (t *IngameShopItemCostType) UnmarshalText(text []byte) error {
	*t = IngameShopItemCostType(string(text))
	return nil
}

