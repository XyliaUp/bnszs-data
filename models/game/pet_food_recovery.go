package game

import (
	"bnszs-data/models"
)

// PetFoodRecovery 模型
type PetFoodRecovery struct {
	models.Record
	Alias           string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	ItemGrade       []int8 `bns:"item-grade;repeat:4;max:9;default:0" json:"item-grade" xml:"item-grade,attr"`
	RecoveryAmount  []int16 `bns:"recovery-amount;repeat:4;max:30000;default:0" json:"recovery-amount" xml:"recovery-amount,attr"`
}

// 指定表名
func (PetFoodRecovery) TableName() string {
	return "PetFoodRecoveryData.xml"
}

// 指定版本
func (PetFoodRecovery) TableVersion() string {
	return "1.0"
}

