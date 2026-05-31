package game

import (
	"bnszs-data/models"
)

// Ranking2RewardGroup 模型
type Ranking2RewardGroup struct {
	models.Record
	Id                                int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	RewardGroupRankingTop             []int32 `bns:"reward-group-ranking-top;repeat:20;max:5000;default:0" json:"reward-group-ranking-top" xml:"reward-group-ranking-top,attr"`
	RewardGroupRankingBottom          []int32 `bns:"reward-group-ranking-bottom;repeat:20;max:5000;default:0" json:"reward-group-ranking-bottom" xml:"reward-group-ranking-bottom,attr"`
	Reward                            []string `bns:"reward;repeat:20;max:0" json:"reward" xml:"reward,attr"`
	EffectRewardGroupRankingTop       []int32 `bns:"effect-reward-group-ranking-top;repeat:20;max:1000;default:0" json:"effect-reward-group-ranking-top" xml:"effect-reward-group-ranking-top,attr"`
	EffectRewardGroupRankingBottom    []int32 `bns:"effect-reward-group-ranking-bottom;repeat:20;max:1000;default:0" json:"effect-reward-group-ranking-bottom" xml:"effect-reward-group-ranking-bottom,attr"`
	EffectReward                      []string `bns:"effect-reward;repeat:20;max:0" json:"effect-reward" xml:"effect-reward,attr"`
	DefaultJobRankingImagesetLarge    string `bns:"default-job-ranking-imageset-large;max:256" json:"default-job-ranking-imageset-large" xml:"default-job-ranking-imageset-large,attr"`
	DefaultJobRankingImageset         string `bns:"default-job-ranking-imageset;max:256" json:"default-job-ranking-imageset" xml:"default-job-ranking-imageset,attr"`
	JobRankingImagesetLarge           []string `bns:"job-ranking-imageset-large;repeat:20;max:256" json:"job-ranking-imageset-large" xml:"job-ranking-imageset-large,attr"`
	JobRankingImageset                []string `bns:"job-ranking-imageset;repeat:20;max:256" json:"job-ranking-imageset" xml:"job-ranking-imageset,attr"`
	DefaultTotalRankingImagesetLarge  string `bns:"default-total-ranking-imageset-large;max:256" json:"default-total-ranking-imageset-large" xml:"default-total-ranking-imageset-large,attr"`
	DefaultTotalRankingImageset       string `bns:"default-total-ranking-imageset;max:256" json:"default-total-ranking-imageset" xml:"default-total-ranking-imageset,attr"`
	TotalRankingImagesetLarge         []string `bns:"total-ranking-imageset-large;repeat:20;max:256" json:"total-ranking-imageset-large" xml:"total-ranking-imageset-large,attr"`
	TotalRankingImageset              []string `bns:"total-ranking-imageset;repeat:20;max:256" json:"total-ranking-imageset" xml:"total-ranking-imageset,attr"`
	RankingBuffImageset               []string `bns:"ranking-buff-imageset;repeat:20;max:256" json:"ranking-buff-imageset" xml:"ranking-buff-imageset,attr"`
	RankingTopRankerImageset          []string `bns:"ranking-top-ranker-imageset;repeat:3;max:256" json:"ranking-top-ranker-imageset" xml:"ranking-top-ranker-imageset,attr"`
}

// 指定表名
func (Ranking2RewardGroup) TableName() string {
	return "Ranking2RewardGroupData.xml"
}

// 指定版本
func (Ranking2RewardGroup) TableVersion() string {
	return "3.0"
}

