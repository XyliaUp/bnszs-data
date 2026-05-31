package game

import (
	"bnszs-data/models"
)

// BossChallenge 模型
type BossChallenge struct {
	models.Record
	Zone                         string `bns:"zone;required:true;max:0" json:"zone" xml:"zone,attr"`
	Id                           int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	RequireScore                 int16 `bns:"require-score;required:true;min:-32768;max:32767" json:"require-score" xml:"require-score,attr"`
	LastRound                    int16 `bns:"last-round;min:-32768;max:32767" json:"last-round" xml:"last-round,attr"`
	Alias                        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Group                        string `bns:"group;max:0" json:"group" xml:"group,attr"`
	AttractionQuest              []string `bns:"attraction-quest;repeat:5;max:0" json:"attraction-quest" xml:"attraction-quest,attr"`
	EnableHeartCount             bool `bns:"enable-heart-count;max:0;default:n" json:"enable-heart-count" xml:"enable-heart-count,attr"`
	MaxInstantHeartCount         int8 `bns:"max-instant-heart-count;min:-128;max:127;default:0" json:"max-instant-heart-count" xml:"max-instant-heart-count,attr"`
	RequiredLevel                int8 `bns:"required-level;max:100;default:0" json:"required-level" xml:"required-level,attr"`
	RequiredMasteryLevel         int8 `bns:"required-mastery-level;max:100;default:0" json:"required-mastery-level" xml:"required-mastery-level,attr"`
	RequiredPrecedingQuest       []string `bns:"required-preceding-quest;repeat:3;max:0" json:"required-preceding-quest" xml:"required-preceding-quest,attr"`
	RequiredPrecedingQuestCheck  BossChallengeRequiredPrecedingQuestCheck `bns:"required-preceding-quest-check;max:0;default:and" json:"required-preceding-quest-check" xml:"required-preceding-quest-check,attr"`
	BossChallengeName2           string `bns:"boss-challenge-name2;max:0" json:"boss-challenge-name2" xml:"boss-challenge-name2,attr"`
	BossChallengeDesc            string `bns:"boss-challenge-desc;max:0" json:"boss-challenge-desc" xml:"boss-challenge-desc,attr"`
	UiTextGrade                  int8 `bns:"ui-text-grade;min:-128;max:8;default:0" json:"ui-text-grade" xml:"ui-text-grade,attr"`
	RewardSummary                string `bns:"reward-summary;max:0" json:"reward-summary" xml:"reward-summary,attr"`
	RecommandLevelMin            int8 `bns:"recommand-level-min;min:-128;max:127;default:0" json:"recommand-level-min" xml:"recommand-level-min,attr"`
	RecommandLevelMax            int8 `bns:"recommand-level-max;min:-128;max:127;default:0" json:"recommand-level-max" xml:"recommand-level-max,attr"`
	RecommandMasteryLevelMin     int8 `bns:"recommand-mastery-level-min;min:-128;max:127;default:0" json:"recommand-mastery-level-min" xml:"recommand-mastery-level-min,attr"`
	RecommandMasteryLevelMax     int8 `bns:"recommand-mastery-level-max;min:-128;max:127;default:0" json:"recommand-mastery-level-max" xml:"recommand-mastery-level-max,attr"`
	RecommendAttackPower         int16 `bns:"recommend-attack-power;max:9999;default:0" json:"recommend-attack-power" xml:"recommend-attack-power,attr"`
	StandardGearWeapon           string `bns:"standard-gear-weapon;required:true;max:0" json:"standard-gear-weapon" xml:"standard-gear-weapon,attr"`
	DisplayQuests                []string `bns:"display-quests;repeat:12;max:0" json:"display-quests" xml:"display-quests,attr"`
	EnableInfiniteHyperEnergy    bool `bns:"enable-infinite-hyper-energy;max:0;default:n" json:"enable-infinite-hyper-energy" xml:"enable-infinite-hyper-energy,attr"`
	Tactic                       string `bns:"tactic;max:0" json:"tactic" xml:"tactic,attr"`
	RecommendAlias               string `bns:"recommend-alias;max:0" json:"recommend-alias" xml:"recommend-alias,attr"`
}

// 指定表名
func (BossChallenge) TableName() string {
	return "BossChallengeData.xml"
}

// 指定版本
func (BossChallenge) TableVersion() string {
	return "0.10"
}


// BossChallengeRequiredPrecedingQuestCheck 枚举类型定义
type BossChallengeRequiredPrecedingQuestCheck string

const (
	BossChallengeRequiredPrecedingQuestCheck_AND BossChallengeRequiredPrecedingQuestCheck = "and"
	BossChallengeRequiredPrecedingQuestCheck_OR BossChallengeRequiredPrecedingQuestCheck = "or"
)

func (t *BossChallengeRequiredPrecedingQuestCheck) UnmarshalText(text []byte) error {
	*t = BossChallengeRequiredPrecedingQuestCheck(string(text))
	return nil
}

