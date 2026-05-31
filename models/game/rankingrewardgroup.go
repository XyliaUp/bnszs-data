package game

import (
	"bnszs-data/models"
)

// Rankingrewardgroup 模型
type Rankingrewardgroup struct {
	models.Record
	RewardGroupId                     int16 `bns:"reward-group-id;key:true;required:true;min:-32768;max:32767" json:"reward-group-id" xml:"reward-group-id,attr"`
	RewardGroupAlias                  string `bns:"reward-group-alias;max:70" json:"reward-group-alias" xml:"reward-group-alias,attr"`
	RewardGroupTop                    []int32 `bns:"reward-group-top;repeat:20;max:100000;default:0" json:"reward-group-top" xml:"reward-group-top,attr"`
	RewardGroupBottom                 []int32 `bns:"reward-group-bottom;repeat:20;max:100000;default:0" json:"reward-group-bottom" xml:"reward-group-bottom,attr"`
	RewardData                        []string `bns:"reward-data;repeat:20;max:0" json:"reward-data" xml:"reward-data,attr"`
	DefaultJobRankingImagesetLarge    string `bns:"default-job-ranking-imageset-large;max:50" json:"default-job-ranking-imageset-large" xml:"default-job-ranking-imageset-large,attr"`
	DefaultJobRankingImageset         string `bns:"default-job-ranking-imageset;max:50" json:"default-job-ranking-imageset" xml:"default-job-ranking-imageset,attr"`
	JobRankingImagesetLarge           []string `bns:"job-ranking-imageset-large;repeat:20;max:50" json:"job-ranking-imageset-large" xml:"job-ranking-imageset-large,attr"`
	JobRankingImageset                []string `bns:"job-ranking-imageset;repeat:20;max:50" json:"job-ranking-imageset" xml:"job-ranking-imageset,attr"`
	DefaultTotalRankingImagesetLarge  string `bns:"default-total-ranking-imageset-large;max:50" json:"default-total-ranking-imageset-large" xml:"default-total-ranking-imageset-large,attr"`
	DefaultTotalRankingImageset       string `bns:"default-total-ranking-imageset;max:50" json:"default-total-ranking-imageset" xml:"default-total-ranking-imageset,attr"`
	TotalRankingImagesetLarge         []string `bns:"total-ranking-imageset-large;repeat:20;max:50" json:"total-ranking-imageset-large" xml:"total-ranking-imageset-large,attr"`
	TotalRankingImageset              []string `bns:"total-ranking-imageset;repeat:20;max:50" json:"total-ranking-imageset" xml:"total-ranking-imageset,attr"`
	RankingBuffImageset               []string `bns:"ranking-buff-imageset;repeat:20;max:50" json:"ranking-buff-imageset" xml:"ranking-buff-imageset,attr"`
}

// 指定表名
func (Rankingrewardgroup) TableName() string {
	return "RankingrewardgroupData.xml"
}

// 指定版本
func (Rankingrewardgroup) TableVersion() string {
	return "0.6"
}

