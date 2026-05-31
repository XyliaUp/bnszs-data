package game

import (
	"bnszs-data/models"
)

// DifficultyTypeModify 模型
type DifficultyTypeModify struct {
	models.Record
	Alias                      string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	BerserkSequenceInvokeTime  []string `bns:"berserk-sequence-invoke-time;repeat:3;max:1800000;default:0" json:"berserk-sequence-invoke-time" xml:"berserk-sequence-invoke-time,attr"`
}

// 指定表名
func (DifficultyTypeModify) TableName() string {
	return "DifficultyTypeModifyData.xml"
}

// 指定版本
func (DifficultyTypeModify) TableVersion() string {
	return "0.2"
}

