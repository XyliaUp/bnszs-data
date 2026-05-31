package game

import (
	"bnszs-data/models"
)

// Ranking2Tier 模型
type Ranking2Tier struct {
	models.Record
	Id                        int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                     string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	MinScore                  []int32 `bns:"min-score;repeat:20;default:0" json:"min-score" xml:"min-score,attr"`
	MinRank                   []int32 `bns:"min-rank;repeat:20;default:0" json:"min-rank" xml:"min-rank,attr"`
	TierTitle                 []string `bns:"tier-title;repeat:20;max:0" json:"tier-title" xml:"tier-title,attr"`
	TierImage                 []string `bns:"tier-image;repeat:20;max:256" json:"tier-image" xml:"tier-image,attr"`
	TierImageSmall            []string `bns:"tier-image-small;repeat:20;max:256" json:"tier-image-small" xml:"tier-image-small,attr"`
	GaugeColorConditional     []string `bns:"gauge-color-conditional;repeat:5;max:8;default:#FF5E00" json:"gauge-color-conditional" xml:"gauge-color-conditional,attr"`
	GaugeColorFixed           []string `bns:"gauge-color-fixed;repeat:20;max:8;default:#FF5E00" json:"gauge-color-fixed" xml:"gauge-color-fixed,attr"`
	GaugePercentageCondition  []int32 `bns:"gauge-percentage-condition;repeat:5;min:-2147483647;default:-1" json:"gauge-percentage-condition" xml:"gauge-percentage-condition,attr"`
}

// 指定表名
func (Ranking2Tier) TableName() string {
	return "Ranking2TierData.xml"
}

// 指定版本
func (Ranking2Tier) TableVersion() string {
	return "2.5"
}

