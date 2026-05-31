package game

import (
	"bnszs-data/models"
)

// BattleRoyalField 模型
type BattleRoyalField struct {
	models.Record
	Id                                    int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                                 string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Zone                                  string `bns:"zone;required:true;max:0" json:"zone" xml:"zone,attr"`
	PublicRaid                            string `bns:"public-raid;required:true;max:0" json:"public-raid" xml:"public-raid,attr"`
	RequiredLevel                         int8 `bns:"required-level;max:100;default:0" json:"required-level" xml:"required-level,attr"`
	RequiredMasteryLevel                  int8 `bns:"required-mastery-level;max:100;default:0" json:"required-mastery-level" xml:"required-mastery-level,attr"`
	RequiredMemberCountPartyModeMatching  int8 `bns:"required-member-count-party-mode-matching;min:3;max:3;default:3" json:"required-member-count-party-mode-matching" xml:"required-member-count-party-mode-matching,attr"`
	RequiredPartyCountPartyModeMatching   int8 `bns:"required-party-count-party-mode-matching;min:2;max:20;default:20" json:"required-party-count-party-mode-matching" xml:"required-party-count-party-mode-matching,attr"`
	AvailablePartyModeMatchingWeeklyTime  string `bns:"available-party-mode-matching-weekly-time;max:0" json:"available-party-mode-matching-weekly-time" xml:"available-party-mode-matching-weekly-time,attr"`
	WaitingDurationSecond                 int16 `bns:"waiting-duration-second;min:80;max:32767;default:80" json:"waiting-duration-second" xml:"waiting-duration-second,attr"`
	StandByDuration                       string `bns:"stand-by-duration;min:-2147483647;default:0" json:"stand-by-duration" xml:"stand-by-duration,attr"`
	WaitingTimeBeforeCombat               string `bns:"waiting-time-before-combat;min:-2147483647;default:0" json:"waiting-time-before-combat" xml:"waiting-time-before-combat,attr"`
	Group                                 string `bns:"group;max:0" json:"group" xml:"group,attr"`
	WaitingTimeBeforeMove                 string `bns:"waiting-time-before-move;required:true;min:1" json:"waiting-time-before-move" xml:"waiting-time-before-move,attr"`
	EnterPcSpawn                          string `bns:"enter-pc-spawn;required:true;max:0" json:"enter-pc-spawn" xml:"enter-pc-spawn,attr"`
	ExtraSkillContextScript               string `bns:"extra-skill-context-script;max:0" json:"extra-skill-context-script" xml:"extra-skill-context-script,attr"`
	EnableInfiniteHyperEnergy             bool `bns:"enable-infinite-hyper-energy;max:0;default:n" json:"enable-infinite-hyper-energy" xml:"enable-infinite-hyper-energy,attr"`
	WaitingTimeBeforeStart                string `bns:"waiting-time-before-start;min:-2147483647;default:0" json:"waiting-time-before-start" xml:"waiting-time-before-start,attr"`
	CameraMaxDistance                     float32 `bns:"camera-max-distance;max:0;default:50" json:"camera-max-distance" xml:"camera-max-distance,attr"`
	StartConditionGuideTimerDelay         float32 `bns:"start-condition-guide-timer-delay;max:0;default:20000" json:"start-condition-guide-timer-delay" xml:"start-condition-guide-timer-delay,attr"`
	SurvivorEscapeDelay                   float32 `bns:"survivor-escape-delay;max:0;default:10000" json:"survivor-escape-delay" xml:"survivor-escape-delay,attr"`
	Name2                                 string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	Desc                                  string `bns:"desc;max:0" json:"desc" xml:"desc,attr"`
	RewardSummary                         string `bns:"reward-summary;max:0" json:"reward-summary" xml:"reward-summary,attr"`
}

// 指定表名
func (BattleRoyalField) TableName() string {
	return "BattleRoyalFieldData.xml"
}

// 指定版本
func (BattleRoyalField) TableVersion() string {
	return "0.21"
}

