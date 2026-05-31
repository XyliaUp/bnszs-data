package game

import (
	"bnszs-data/models"
)

// ExpandSkillPage 模型
type ExpandSkillPage struct {
	models.Record
	SkillPage          int8 `bns:"skill-page;key:true;required:true;min:1;max:5" json:"skill-page" xml:"skill-page,attr"`
	Money              int32 `bns:"money;required:true;min:-2147483647" json:"money" xml:"money,attr"`
	ChargeType         ExpandSkillPageChargeType `bns:"charge-type;max:0;default:item-or-money" json:"charge-type" xml:"charge-type,attr"`
	RequiredItem       []string `bns:"required-item;repeat:4;max:0" json:"required-item" xml:"required-item,attr"`
	RequiredItemCount  []int8 `bns:"required-item-count;repeat:4;min:-128;max:127;default:1" json:"required-item-count" xml:"required-item-count,attr"`
}

// 指定表名
func (ExpandSkillPage) TableName() string {
	return "ExpandSkillPageData.xml"
}

// 指定版本
func (ExpandSkillPage) TableVersion() string {
	return "0.1"
}


// ExpandSkillPageChargeType 枚举类型定义
type ExpandSkillPageChargeType string

const (
	ExpandSkillPageChargeType_ITEM ExpandSkillPageChargeType = "item"
	ExpandSkillPageChargeType_MONEY ExpandSkillPageChargeType = "money"
	ExpandSkillPageChargeType_ITEM_OR_MONEY ExpandSkillPageChargeType = "item-or-money"
)

func (t *ExpandSkillPageChargeType) UnmarshalText(text []byte) error {
	*t = ExpandSkillPageChargeType(string(text))
	return nil
}

