package game

import (
	"bnszs-data/models"
)

// ItemRandomAbilitySection 模型
type ItemRandomAbilitySection struct {
	models.Record
	Alias                             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	VariationValueMin                 int32 `bns:"variation-value-min;min:-2147483647;default:0" json:"variation-value-min" xml:"variation-value-min,attr"`
	VariationValueMax                 int32 `bns:"variation-value-max;min:-2147483647;default:0" json:"variation-value-max" xml:"variation-value-max,attr"`
	VariationValueWithSpecialItemMin  int32 `bns:"variation-value-with-special-item-min;min:-2147483647;default:0" json:"variation-value-with-special-item-min" xml:"variation-value-with-special-item-min,attr"`
	VariationValueWithSpecialItemMax  int32 `bns:"variation-value-with-special-item-max;min:-2147483647;default:0" json:"variation-value-with-special-item-max" xml:"variation-value-with-special-item-max,attr"`
	DistributionType                  string `bns:"distribution-type;max:0" json:"distribution-type" xml:"distribution-type,attr"`
}

// 指定表名
func (ItemRandomAbilitySection) TableName() string {
	return "ItemRandomAbilitySectionData.xml"
}

// 指定版本
func (ItemRandomAbilitySection) TableVersion() string {
	return "0.3"
}

