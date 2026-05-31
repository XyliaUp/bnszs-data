package game

import (
	"bnszs-data/models"
)

// Reward 模型
type Reward struct {
	models.Record
	Id                                int64 `bns:"id;key:true;required:true;min:-9223372036854775807;max:9223372036854775807" json:"id" xml:"id,attr"`
	Alias                             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher                         RewardPublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	BlindAuction                      bool `bns:"blind-auction;max:0;default:n" json:"blind-auction" xml:"blind-auction,attr"`
	FixedItem                         []string `bns:"fixed-item;repeat:8;max:0" json:"fixed-item" xml:"fixed-item,attr"`
	FixedItemMin                      []int16 `bns:"fixed-item-min;repeat:8;min:1;max:10000;default:1" json:"fixed-item-min" xml:"fixed-item-min,attr"`
	FixedItemMax                      []int16 `bns:"fixed-item-max;repeat:8;min:1;max:10000;default:1" json:"fixed-item-max" xml:"fixed-item-max,attr"`
	Group12Probability                int16 `bns:"group-1-2-probability;required:true;max:100" json:"group-1-2-probability" xml:"group-1-2-probability,attr"`
	Group1ProbWeight                  int16 `bns:"group-1-prob-weight;max:1000;default:0" json:"group-1-prob-weight" xml:"group-1-prob-weight,attr"`
	Group1Item                        []string `bns:"group-1-item;repeat:16;max:0" json:"group-1-item" xml:"group-1-item,attr"`
	Group1AssuredCount                int8 `bns:"group-1-assured-count;max:16;default:0" json:"group-1-assured-count" xml:"group-1-assured-count,attr"`
	Group1ItemTotalCount              int8 `bns:"group-1-item-total-count;min:-128;max:127;default:0" json:"group-1-item-total-count" xml:"group-1-item-total-count,attr"`
	Group2ProbWeight                  int16 `bns:"group-2-prob-weight;max:1000;default:0" json:"group-2-prob-weight" xml:"group-2-prob-weight,attr"`
	Group2Item                        []string `bns:"group-2-item;repeat:16;max:0" json:"group-2-item" xml:"group-2-item,attr"`
	Group2AssuredCount                int8 `bns:"group-2-assured-count;max:16;default:0" json:"group-2-assured-count" xml:"group-2-assured-count,attr"`
	Group2ItemTotalCount              int8 `bns:"group-2-item-total-count;min:-128;max:127;default:0" json:"group-2-item-total-count" xml:"group-2-item-total-count,attr"`
	Group12TotalProbWeight            int32 `bns:"group-1-2-total-prob-weight;min:-2147483647;default:0" json:"group-1-2-total-prob-weight" xml:"group-1-2-total-prob-weight,attr"`
	Group3Probability                 int16 `bns:"group-3-probability;required:true;max:100" json:"group-3-probability" xml:"group-3-probability,attr"`
	Group3Item                        []string `bns:"group-3-item;repeat:32;max:0" json:"group-3-item" xml:"group-3-item,attr"`
	Group3ItemProbWeight              []int16 `bns:"group-3-item-prob-weight;repeat:32;max:1000;default:0" json:"group-3-item-prob-weight" xml:"group-3-item-prob-weight,attr"`
	Group3ItemTotalProbWeight         int32 `bns:"group-3-item-total-prob-weight;min:-2147483647;default:0" json:"group-3-item-total-prob-weight" xml:"group-3-item-total-prob-weight,attr"`
	Group3ItemTotalCount              int8 `bns:"group-3-item-total-count;min:-128;max:127;default:0" json:"group-3-item-total-count" xml:"group-3-item-total-count,attr"`
	Group4Probability                 int16 `bns:"group-4-probability;required:true;max:100" json:"group-4-probability" xml:"group-4-probability,attr"`
	Group4Item                        []string `bns:"group-4-item;repeat:10;max:0" json:"group-4-item" xml:"group-4-item,attr"`
	Group4SelectedCount               int8 `bns:"group-4-selected-count;max:10;default:0" json:"group-4-selected-count" xml:"group-4-selected-count,attr"`
	Group4ItemMin                     []int32 `bns:"group-4-item-min;repeat:10;min:1;max:1000000;default:1" json:"group-4-item-min" xml:"group-4-item-min,attr"`
	Group4ItemMax                     []int32 `bns:"group-4-item-max;repeat:10;min:1;max:1000000;default:1" json:"group-4-item-max" xml:"group-4-item-max,attr"`
	Group4ItemTotalCount              int8 `bns:"group-4-item-total-count;min:-128;max:127;default:0" json:"group-4-item-total-count" xml:"group-4-item-total-count,attr"`
	Group5Probability                 int16 `bns:"group-5-probability;required:true;max:100" json:"group-5-probability" xml:"group-5-probability,attr"`
	Group5Item                        []string `bns:"group-5-item;repeat:10;max:0" json:"group-5-item" xml:"group-5-item,attr"`
	Group5SelectedCount               int8 `bns:"group-5-selected-count;max:10;default:0" json:"group-5-selected-count" xml:"group-5-selected-count,attr"`
	Group5ItemMin                     []int32 `bns:"group-5-item-min;repeat:10;min:1;max:1000000;default:1" json:"group-5-item-min" xml:"group-5-item-min,attr"`
	Group5ItemMax                     []int32 `bns:"group-5-item-max;repeat:10;min:1;max:1000000;default:1" json:"group-5-item-max" xml:"group-5-item-max,attr"`
	Group5ItemTotalCount              int8 `bns:"group-5-item-total-count;min:-128;max:127;default:0" json:"group-5-item-total-count" xml:"group-5-item-total-count,attr"`
	RareItem                          []string `bns:"rare-item;repeat:120;max:0" json:"rare-item" xml:"rare-item,attr"`
	RareItemProbWeightType            int32 `bns:"rare-item-prob-weight-type;min:10000;max:1000000000;default:10000" json:"rare-item-prob-weight-type" xml:"rare-item-prob-weight-type,attr"`
	RareItemProbWeight                []int32 `bns:"rare-item-prob-weight;repeat:120;max:1000000000;default:0" json:"rare-item-prob-weight" xml:"rare-item-prob-weight,attr"`
	RareItemTotalCount                int8 `bns:"rare-item-total-count;min:-128;max:127;default:0" json:"rare-item-total-count" xml:"rare-item-total-count,attr"`
	RareItemMin                       []int16 `bns:"rare-item-min;repeat:120;min:1;max:30000;default:1" json:"rare-item-min" xml:"rare-item-min,attr"`
	RareItemMax                       []int16 `bns:"rare-item-max;repeat:120;min:1;max:30000;default:1" json:"rare-item-max" xml:"rare-item-max,attr"`
	SelectedItem                      []string `bns:"selected-item;repeat:64;max:0" json:"selected-item" xml:"selected-item,attr"`
	SelectedItemCount                 []int16 `bns:"selected-item-count;repeat:64;max:10000;default:0" json:"selected-item-count" xml:"selected-item-count,attr"`
	SelectedItemAssuredCount          int8 `bns:"selected-item-assured-count;max:8;default:0" json:"selected-item-assured-count" xml:"selected-item-assured-count,attr"`
	RandomItem                        []string `bns:"random-item;repeat:90;max:0" json:"random-item" xml:"random-item,attr"`
	SmartFixedReward                  []string `bns:"smart-fixed-reward;repeat:8;max:0" json:"smart-fixed-reward" xml:"smart-fixed-reward,attr"`
	SmartGroup12Probability           int16 `bns:"smart-group-1-2-probability;required:true;max:100" json:"smart-group-1-2-probability" xml:"smart-group-1-2-probability,attr"`
	SmartGroup1ProbWeight             int16 `bns:"smart-group-1-prob-weight;max:1000;default:0" json:"smart-group-1-prob-weight" xml:"smart-group-1-prob-weight,attr"`
	SmartGroup1Reward                 []string `bns:"smart-group-1-reward;repeat:16;max:0" json:"smart-group-1-reward" xml:"smart-group-1-reward,attr"`
	SmartGroup1AssuredCount           int8 `bns:"smart-group-1-assured-count;max:16;default:0" json:"smart-group-1-assured-count" xml:"smart-group-1-assured-count,attr"`
	SmartGroup1RewardTotalCount       int8 `bns:"smart-group-1-reward-total-count;min:-128;max:127;default:0" json:"smart-group-1-reward-total-count" xml:"smart-group-1-reward-total-count,attr"`
	SmartGroup2ProbWeight             int16 `bns:"smart-group-2-prob-weight;max:1000;default:0" json:"smart-group-2-prob-weight" xml:"smart-group-2-prob-weight,attr"`
	SmartGroup2Reward                 []string `bns:"smart-group-2-reward;repeat:16;max:0" json:"smart-group-2-reward" xml:"smart-group-2-reward,attr"`
	SmartGroup2AssuredCount           int8 `bns:"smart-group-2-assured-count;max:16;default:0" json:"smart-group-2-assured-count" xml:"smart-group-2-assured-count,attr"`
	SmartGroup2RewardTotalCount       int8 `bns:"smart-group-2-reward-total-count;min:-128;max:127;default:0" json:"smart-group-2-reward-total-count" xml:"smart-group-2-reward-total-count,attr"`
	SmartGroup12TotalProbWeight       int32 `bns:"smart-group-1-2-total-prob-weight;min:-2147483647;default:0" json:"smart-group-1-2-total-prob-weight" xml:"smart-group-1-2-total-prob-weight,attr"`
	SmartGroup3Probability            int16 `bns:"smart-group-3-probability;required:true;max:100" json:"smart-group-3-probability" xml:"smart-group-3-probability,attr"`
	SmartGroup3Reward                 []string `bns:"smart-group-3-reward;repeat:32;max:0" json:"smart-group-3-reward" xml:"smart-group-3-reward,attr"`
	SmartGroup3RewardProbWeight       []int16 `bns:"smart-group-3-reward-prob-weight;repeat:32;max:1000;default:0" json:"smart-group-3-reward-prob-weight" xml:"smart-group-3-reward-prob-weight,attr"`
	SmartGroup3RewardTotalProbWeight  int32 `bns:"smart-group-3-reward-total-prob-weight;min:-2147483647;default:0" json:"smart-group-3-reward-total-prob-weight" xml:"smart-group-3-reward-total-prob-weight,attr"`
	SmartGroup3RewardTotalCount       int8 `bns:"smart-group-3-reward-total-count;min:-128;max:127;default:0" json:"smart-group-3-reward-total-count" xml:"smart-group-3-reward-total-count,attr"`
	SmartGroup4Probability            int16 `bns:"smart-group-4-probability;required:true;max:100" json:"smart-group-4-probability" xml:"smart-group-4-probability,attr"`
	SmartGroup4Reward                 []string `bns:"smart-group-4-reward;repeat:10;max:0" json:"smart-group-4-reward" xml:"smart-group-4-reward,attr"`
	SmartGroup4SelectedCount          int8 `bns:"smart-group-4-selected-count;max:10;default:0" json:"smart-group-4-selected-count" xml:"smart-group-4-selected-count,attr"`
	SmartGroup4RewardTotalCount       int8 `bns:"smart-group-4-reward-total-count;min:-128;max:127;default:0" json:"smart-group-4-reward-total-count" xml:"smart-group-4-reward-total-count,attr"`
	SmartGroup5Probability            int16 `bns:"smart-group-5-probability;required:true;max:100" json:"smart-group-5-probability" xml:"smart-group-5-probability,attr"`
	SmartGroup5Reward                 []string `bns:"smart-group-5-reward;repeat:10;max:0" json:"smart-group-5-reward" xml:"smart-group-5-reward,attr"`
	SmartGroup5SelectedCount          int8 `bns:"smart-group-5-selected-count;max:10;default:0" json:"smart-group-5-selected-count" xml:"smart-group-5-selected-count,attr"`
	SmartGroup5RewardTotalCount       int8 `bns:"smart-group-5-reward-total-count;min:-128;max:127;default:0" json:"smart-group-5-reward-total-count" xml:"smart-group-5-reward-total-count,attr"`
	SmartRareReward                   []string `bns:"smart-rare-reward;repeat:120;max:0" json:"smart-rare-reward" xml:"smart-rare-reward,attr"`
	SmartRareRewardProbWeightType     int32 `bns:"smart-rare-reward-prob-weight-type;min:10000;max:1000000000;default:10000" json:"smart-rare-reward-prob-weight-type" xml:"smart-rare-reward-prob-weight-type,attr"`
	SmartRareRewardProbWeight         []int32 `bns:"smart-rare-reward-prob-weight;repeat:120;max:1000000000;default:0" json:"smart-rare-reward-prob-weight" xml:"smart-rare-reward-prob-weight,attr"`
	SmartRareRewardTotalCount         int8 `bns:"smart-rare-reward-total-count;min:-128;max:127;default:0" json:"smart-rare-reward-total-count" xml:"smart-rare-reward-total-count,attr"`
}

// 指定表名
func (Reward) TableName() string {
	return "RewardData.xml"
}

// 指定版本
func (Reward) TableVersion() string {
	return "2.47"
}


// RewardPublisher 枚举类型定义
type RewardPublisher string

const (
	RewardPublisher_NONE RewardPublisher = "NONE"
	RewardPublisher_NCK RewardPublisher = "NCK"
	RewardPublisher_NCA RewardPublisher = "NCA"
	RewardPublisher_NCJ RewardPublisher = "NCJ"
	RewardPublisher_NCT RewardPublisher = "NCT"
	RewardPublisher_INV RewardPublisher = "INV"
	RewardPublisher_TX RewardPublisher = "TX"
	RewardPublisher_NCK_NEO_GOLD RewardPublisher = "NCK_NEO_GOLD"
)

func (t *RewardPublisher) UnmarshalText(text []byte) error {
	*t = RewardPublisher(string(text))
	return nil
}

