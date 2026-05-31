package game

import (
	"bnszs-data/models"
)

// SoulBoostGradeReward 模型
type SoulBoostGradeReward struct {
	models.Record
	Id            int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias         string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Item          []string `bns:"item;repeat:8;max:0" json:"item" xml:"item,attr"`
	ItemCount     []int16 `bns:"item-count;repeat:8;min:1;max:32767;default:1" json:"item-count" xml:"item-count,attr"`
	Contribution  int32 `bns:"contribution;default:0" json:"contribution" xml:"contribution,attr"`
}

// 指定表名
func (SoulBoostGradeReward) TableName() string {
	return "SoulBoostGradeRewardData.xml"
}

// 指定版本
func (SoulBoostGradeReward) TableVersion() string {
	return "2.0"
}

