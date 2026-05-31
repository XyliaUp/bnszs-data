package game

import (
	"bnszs-data/models"
)

// CraftRecipeStep 模型
type CraftRecipeStep struct {
	models.Record
	Alias               string `bns:"alias;required:true;max:50" json:"alias" xml:"alias,attr"`
	TimeCost            int32 `bns:"time-cost;required:true;min:-2147483647" json:"time-cost" xml:"time-cost,attr"`
	OutputId            []int64 `bns:"output-id;repeat:3;min:-9223372036854775807;max:9223372036854775807;default:0" json:"output-id" xml:"output-id,attr"`
	OutputAmount        []int16 `bns:"output-amount;repeat:3;min:-32768;max:32767;default:0" json:"output-amount" xml:"output-amount,attr"`
	OutputCustomizable  []bool `bns:"output-customizable;repeat:3;max:0;default:n" json:"output-customizable" xml:"output-customizable,attr"`
}

// 指定表名
func (CraftRecipeStep) TableName() string {
	return "CraftRecipeStepData.xml"
}

// 指定版本
func (CraftRecipeStep) TableVersion() string {
	return "0.3"
}

