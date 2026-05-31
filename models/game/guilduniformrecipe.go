package game

import (
	"bnszs-data/models"
)

// Guilduniformrecipe 模型
type Guilduniformrecipe struct {
	models.Record
	RecipeId               int32 `bns:"recipe-id;key:true;required:true;min:2;max:2000000000" json:"recipe-id" xml:"recipe-id,attr"`
	RequiredItem           []string `bns:"required-item;repeat:2;max:0" json:"required-item" xml:"required-item,attr"`
	RequiredItemCount      []int32 `bns:"required-item-count;repeat:2;max:30000;default:0" json:"required-item-count" xml:"required-item-count,attr"`
	RequiredItemIsBm       []bool `bns:"required-item-is-bm;repeat:2;max:0;default:n" json:"required-item-is-bm" xml:"required-item-is-bm,attr"`
	BankMoney              int32 `bns:"bank-money;required:true;max:1000000000" json:"bank-money" xml:"bank-money,attr"`
	BankRequiredItem       []string `bns:"bank-required-item;repeat:5;max:0" json:"bank-required-item" xml:"bank-required-item,attr"`
	BankRequiredItemCount  []int32 `bns:"bank-required-item-count;repeat:5;max:30000;default:0" json:"bank-required-item-count" xml:"bank-required-item-count,attr"`
}

// 指定表名
func (Guilduniformrecipe) TableName() string {
	return "GuilduniformrecipeData.xml"
}

// 指定版本
func (Guilduniformrecipe) TableVersion() string {
	return "0.1"
}

