package game

import (
	"bnszs-data/models"
)

// SkillTrainByItemList 模型
type SkillTrainByItemList struct {
	models.Record
	Alias                     string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	ChangeSet                 []string `bns:"change-set;repeat:15;max:0" json:"change-set" xml:"change-set,attr"`
	ChangeSetProbWeight       []int16 `bns:"change-set-prob-weight;repeat:15;max:32767;default:0" json:"change-set-prob-weight" xml:"change-set-prob-weight,attr"`
	ChangeSetTotalProbWeight  int32 `bns:"change-set-total-prob-weight;min:-2147483647;default:0" json:"change-set-total-prob-weight" xml:"change-set-total-prob-weight,attr"`
	ChangeSetTotalCount       int8 `bns:"change-set-total-count;min:-128;max:127;default:0" json:"change-set-total-count" xml:"change-set-total-count,attr"`
	DrawEnable                bool `bns:"draw-enable;max:0;default:n" json:"draw-enable" xml:"draw-enable,attr"`
}

// 指定表名
func (SkillTrainByItemList) TableName() string {
	return "SkillTrainByItemListData.xml"
}

// 指定版本
func (SkillTrainByItemList) TableVersion() string {
	return "2.2"
}

