package game

import (
	"bnszs-data/models"
)

// Slatescroll 模型
type Slatescroll struct {
	models.Record
	Alias            string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	IngredientItem   []string `bns:"ingredient-item;repeat:5;max:0" json:"ingredient-item" xml:"ingredient-item,attr"`
	IngredientCount  []int16 `bns:"ingredient-count;repeat:5;min:-32768;max:32767;default:0" json:"ingredient-count" xml:"ingredient-count,attr"`
	IngredientMoney  int32 `bns:"ingredient-money;max:2000000000;default:0" json:"ingredient-money" xml:"ingredient-money,attr"`
	SecondaryCash    string `bns:"secondary-cash;max:0" json:"secondary-cash" xml:"secondary-cash,attr"`
}

// 指定表名
func (Slatescroll) TableName() string {
	return "SlatescrollData.xml"
}

// 指定版本
func (Slatescroll) TableVersion() string {
	return "0.4"
}

