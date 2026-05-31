package game

import (
	"bnszs-data/models"
)

// FeedbackSkillScore 模型
type FeedbackSkillScore struct {
	models.Record
	Alias        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Skill        string `bns:"skill;required:true;max:0" json:"skill" xml:"skill,attr"`
	SkillResult  FeedbackSkillScoreSkillResult `bns:"skill-result;repeat:8;max:0;default:none" json:"skill-result" xml:"skill-result,attr"`
}

// 指定表名
func (FeedbackSkillScore) TableName() string {
	return "FeedbackSkillScoreData.xml"
}

// 指定版本
func (FeedbackSkillScore) TableVersion() string {
	return "1.0"
}


// FeedbackSkillScoreSkillResult 枚举类型定义
type FeedbackSkillScoreSkillResult string

const (
	FeedbackSkillScoreSkillResult_NONE FeedbackSkillScoreSkillResult = "none"
	FeedbackSkillScoreSkillResult_HIT FeedbackSkillScoreSkillResult = "hit"
	FeedbackSkillScoreSkillResult_MISS FeedbackSkillScoreSkillResult = "miss"
	FeedbackSkillScoreSkillResult_DODGE FeedbackSkillScoreSkillResult = "dodge"
	FeedbackSkillScoreSkillResult_PARRY FeedbackSkillScoreSkillResult = "parry"
	FeedbackSkillScoreSkillResult_PERFECT_PARRY FeedbackSkillScoreSkillResult = "perfect-parry"
	FeedbackSkillScoreSkillResult_BOUNCE FeedbackSkillScoreSkillResult = "bounce"
	FeedbackSkillScoreSkillResult_COUNTER FeedbackSkillScoreSkillResult = "counter"
	FeedbackSkillScoreSkillResult_CRITICAL_HIT FeedbackSkillScoreSkillResult = "critical-hit"
	FeedbackSkillScoreSkillResult_HIT_CRITICAL_HIT FeedbackSkillScoreSkillResult = "hit-critical-hit"
	FeedbackSkillScoreSkillResult_BACK_HIT_CRITICAL_HIT FeedbackSkillScoreSkillResult = "back-hit-critical-hit"
	FeedbackSkillScoreSkillResult_NOT_HIT FeedbackSkillScoreSkillResult = "not-hit"
	FeedbackSkillScoreSkillResult_ALL FeedbackSkillScoreSkillResult = "all"
	FeedbackSkillScoreSkillResult_HIT_CRITICAL_HIT_PARRY FeedbackSkillScoreSkillResult = "hit-critical-hit-parry"
	FeedbackSkillScoreSkillResult_PARRY_PERFECT_PARRY FeedbackSkillScoreSkillResult = "parry-perfect-parry"
	FeedbackSkillScoreSkillResult_FRONT_HIT_CRITICAL_HIT FeedbackSkillScoreSkillResult = "front-hit-critical-hit"
	FeedbackSkillScoreSkillResult_PARRY_PERFECT_PARRY_COUNTER FeedbackSkillScoreSkillResult = "parry-perfect-parry-counter"
	FeedbackSkillScoreSkillResult_PARRY_PERFECT_PARRY_DODGE FeedbackSkillScoreSkillResult = "parry-perfect-parry-dodge"
	FeedbackSkillScoreSkillResult_PARRY_DODGE FeedbackSkillScoreSkillResult = "parry-dodge"
)

func (t *FeedbackSkillScoreSkillResult) UnmarshalText(text []byte) error {
	*t = FeedbackSkillScoreSkillResult(string(text))
	return nil
}

