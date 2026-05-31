package game

import (
	"bnszs-data/models"
)

// FeedbackRank 模型
type FeedbackRank struct {
	models.Record
	Alias      string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	RankType   FeedbackRankRankType `bns:"rank-type;required:true;max:0" json:"rank-type" xml:"rank-type,attr"`
	RankScore  []int32 `bns:"rank-score;repeat:10;min:-2147483647;default:0" json:"rank-score" xml:"rank-score,attr"`
	RankTitle  []string `bns:"rank-title;repeat:10;max:0" json:"rank-title" xml:"rank-title,attr"`
}

// 指定表名
func (FeedbackRank) TableName() string {
	return "FeedbackRankData.xml"
}

// 指定版本
func (FeedbackRank) TableVersion() string {
	return "1.1"
}


// FeedbackRankRankType 枚举类型定义
type FeedbackRankRankType string

const (
	FeedbackRankRankType_NONE FeedbackRankRankType = "none"
	FeedbackRankRankType_ATTACK_DAMAGE FeedbackRankRankType = "attack-damage"
	FeedbackRankRankType_RECEIVED_DAMAGE FeedbackRankRankType = "received-damage"
	FeedbackRankRankType_ATTACK_RESPONSE FeedbackRankRankType = "attack-response"
)

func (t *FeedbackRankRankType) UnmarshalText(text []byte) error {
	*t = FeedbackRankRankType(string(text))
	return nil
}

