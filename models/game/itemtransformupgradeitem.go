package game

import (
	"bnszs-data/models"
)

// Itemtransformupgradeitem 模型
type Itemtransformupgradeitem struct {
	models.Record
	Alias                  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	UpgradeType            ItemtransformupgradeitemUpgradeType `bns:"upgrade-type;required:true;max:0" json:"upgrade-type" xml:"upgrade-type,attr"`
	UpgradeItem            []string `bns:"upgrade-item;repeat:4;max:0" json:"upgrade-item" xml:"upgrade-item,attr"`
	UpgradeItemStackCount  []int8 `bns:"upgrade-item-stack-count;repeat:4;max:100;default:0" json:"upgrade-item-stack-count" xml:"upgrade-item-stack-count,attr"`
}

// 指定表名
func (Itemtransformupgradeitem) TableName() string {
	return "ItemtransformupgradeitemData.xml"
}

// 指定版本
func (Itemtransformupgradeitem) TableVersion() string {
	return "0.1"
}


// ItemtransformupgradeitemUpgradeType 枚举类型定义
type ItemtransformupgradeitemUpgradeType string

const (
	ItemtransformupgradeitemUpgradeType_PREMIUM_ITEM_TRANSFORM ItemtransformupgradeitemUpgradeType = "premium-item-transform"
	ItemtransformupgradeitemUpgradeType_ADD_RARE_ITEM_PROBABILITY_BONUS ItemtransformupgradeitemUpgradeType = "add-rare-item-probability-bonus"
)

func (t *ItemtransformupgradeitemUpgradeType) UnmarshalText(text []byte) error {
	*t = ItemtransformupgradeitemUpgradeType(string(text))
	return nil
}

