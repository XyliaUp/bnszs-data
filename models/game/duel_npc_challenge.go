package game

import (
	"bnszs-data/models"
)

// DuelNpcChallenge 模型
type DuelNpcChallenge struct {
	models.Record
	Id                           int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	SeasonEnable                 bool `bns:"season-enable;max:0;default:n" json:"season-enable" xml:"season-enable,attr"`
	Zone                         string `bns:"zone;required:true;max:0" json:"zone" xml:"zone,attr"`
	Alias                        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Group                        string `bns:"group;max:0" json:"group" xml:"group,attr"`
	RequiredLevel                int8 `bns:"required-level;max:100;default:0" json:"required-level" xml:"required-level,attr"`
	RequiredMasteryLevel         int8 `bns:"required-mastery-level;max:100;default:0" json:"required-mastery-level" xml:"required-mastery-level,attr"`
	RequiredPrecedingQuest       []string `bns:"required-preceding-quest;repeat:3;max:0" json:"required-preceding-quest" xml:"required-preceding-quest,attr"`
	RequiredPrecedingQuestCheck  DuelNpcChallengeRequiredPrecedingQuestCheck `bns:"required-preceding-quest-check;max:0;default:and" json:"required-preceding-quest-check" xml:"required-preceding-quest-check,attr"`
	RecommendAttackPower         int16 `bns:"recommend-attack-power;max:9999;default:0" json:"recommend-attack-power" xml:"recommend-attack-power,attr"`
	StandardGearWeapon           string `bns:"standard-gear-weapon;required:true;max:0" json:"standard-gear-weapon" xml:"standard-gear-weapon,attr"`
	CenterX                      float32 `bns:"center-x;max:0;default:0" json:"center-x" xml:"center-x,attr"`
	CenterY                      float32 `bns:"center-y;max:0;default:0" json:"center-y" xml:"center-y,attr"`
	CenterZ                      float32 `bns:"center-z;max:0;default:0" json:"center-z" xml:"center-z,attr"`
	Radius                       float32 `bns:"radius;max:0;default:0" json:"radius" xml:"radius,attr"`
	DuelNpcSpawnDelay            string `bns:"duel-npc-spawn-delay;max:3600000;default:0" json:"duel-npc-spawn-delay" xml:"duel-npc-spawn-delay,attr"`
	ReadyDuration                string `bns:"ready-duration;max:3600000;default:0" json:"ready-duration" xml:"ready-duration,attr"`
	WaitingTime                  string `bns:"waiting-time;max:3600000;default:0" json:"waiting-time" xml:"waiting-time,attr"`
	StandByTime                  string `bns:"stand-by-time;max:3600000;default:0" json:"stand-by-time" xml:"stand-by-time,attr"`
	ChooseSkillTime              string `bns:"choose-skill-time;max:3600000;default:0" json:"choose-skill-time" xml:"choose-skill-time,attr"`
	ChooseSkillTimeOnly          string `bns:"choose-skill-time-only;max:1000000;default:40000" json:"choose-skill-time-only" xml:"choose-skill-time-only,attr"`
	WatingLeaveTime              string `bns:"wating-leave-time;max:3600000;default:0" json:"wating-leave-time" xml:"wating-leave-time,attr"`
	TotalRound                   int8 `bns:"total-round;min:1;max:20;default:5" json:"total-round" xml:"total-round,attr"`
	MaxFloor                     int16 `bns:"max-floor;min:1;max:100;default:1" json:"max-floor" xml:"max-floor,attr"`
	UsableFloor                  int16 `bns:"usable-floor;min:1;max:100;default:1" json:"usable-floor" xml:"usable-floor,attr"`
	DuelNpcChallengeGroup        []string `bns:"duel-npc-challenge-group;repeat:100;max:0" json:"duel-npc-challenge-group" xml:"duel-npc-challenge-group,attr"`
	CardSelectDelayDuration      string `bns:"card-select-delay-duration;max:3600000;default:0" json:"card-select-delay-duration" xml:"card-select-delay-duration,attr"`
	ChangeFloorDelayDuration     string `bns:"change-floor-delay-duration;max:3600000;default:0" json:"change-floor-delay-duration" xml:"change-floor-delay-duration,attr"`
	ChangeFloorKismetName        []string `bns:"change-floor-kismet-name;repeat:10;max:50" json:"change-floor-kismet-name" xml:"change-floor-kismet-name,attr"`
	ChangeFloorShowName          []string `bns:"change-floor-show-name;repeat:10;max:50" json:"change-floor-show-name" xml:"change-floor-show-name,attr"`
	ResultShowDelayDuration      string `bns:"result-show-delay-duration;max:3600000;default:0" json:"result-show-delay-duration" xml:"result-show-delay-duration,attr"`
	ScrollBossImageset           string `bns:"scroll-boss-imageset;max:256" json:"scroll-boss-imageset" xml:"scroll-boss-imageset,attr"`
	CountdownSoundName           string `bns:"countdown-sound-name;max:50" json:"countdown-sound-name" xml:"countdown-sound-name,attr"`
	ActiveStrategicSkillCount    int8 `bns:"active-strategic-skill-count;min:-128;max:127;default:1" json:"active-strategic-skill-count" xml:"active-strategic-skill-count,attr"`
	PassiveStrategicSkillCount   int8 `bns:"passive-strategic-skill-count;min:-128;max:127;default:6" json:"passive-strategic-skill-count" xml:"passive-strategic-skill-count,attr"`
	Name2                        string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	DungeonName2                 string `bns:"dungeon-name2;required:true;max:0" json:"dungeon-name2" xml:"dungeon-name2,attr"`
	DungeonDesc                  string `bns:"dungeon-desc;required:true;max:0" json:"dungeon-desc" xml:"dungeon-desc,attr"`
	ArenaMinimap                 string `bns:"arena-minimap;max:70" json:"arena-minimap" xml:"arena-minimap,attr"`
	RewardSummary                string `bns:"reward-summary;max:0" json:"reward-summary" xml:"reward-summary,attr"`
	UiTextGrade                  int8 `bns:"ui-text-grade;min:-128;max:8;default:0" json:"ui-text-grade" xml:"ui-text-grade,attr"`
	RecommandLevelMin            int8 `bns:"recommand-level-min;min:-128;max:127;default:0" json:"recommand-level-min" xml:"recommand-level-min,attr"`
	RecommandLevelMax            int8 `bns:"recommand-level-max;min:-128;max:127;default:0" json:"recommand-level-max" xml:"recommand-level-max,attr"`
	RecommandMasteryLevelMin     int8 `bns:"recommand-mastery-level-min;min:-128;max:127;default:0" json:"recommand-mastery-level-min" xml:"recommand-mastery-level-min,attr"`
	RecommandMasteryLevelMax     int8 `bns:"recommand-mastery-level-max;min:-128;max:127;default:0" json:"recommand-mastery-level-max" xml:"recommand-mastery-level-max,attr"`
	DisplayQuests                []string `bns:"display-quests;repeat:12;max:0" json:"display-quests" xml:"display-quests,attr"`
	Tactic                       string `bns:"tactic;max:0" json:"tactic" xml:"tactic,attr"`
	RecommendAlias               string `bns:"recommend-alias;max:0" json:"recommend-alias" xml:"recommend-alias,attr"`
	EntranceQuota                string `bns:"entrance-quota;max:0" json:"entrance-quota" xml:"entrance-quota,attr"`
	ContentsReset                string `bns:"contents-reset;max:0" json:"contents-reset" xml:"contents-reset,attr"`
}

// 指定表名
func (DuelNpcChallenge) TableName() string {
	return "DuelNpcChallengeData.xml"
}

// 指定版本
func (DuelNpcChallenge) TableVersion() string {
	return "2.1"
}


// DuelNpcChallengeRequiredPrecedingQuestCheck 枚举类型定义
type DuelNpcChallengeRequiredPrecedingQuestCheck string

const (
	DuelNpcChallengeRequiredPrecedingQuestCheck_AND DuelNpcChallengeRequiredPrecedingQuestCheck = "and"
	DuelNpcChallengeRequiredPrecedingQuestCheck_OR DuelNpcChallengeRequiredPrecedingQuestCheck = "or"
)

func (t *DuelNpcChallengeRequiredPrecedingQuestCheck) UnmarshalText(text []byte) error {
	*t = DuelNpcChallengeRequiredPrecedingQuestCheck(string(text))
	return nil
}

