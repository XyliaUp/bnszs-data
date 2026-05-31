package game

import (
	"bnszs-data/models"
)

// DuelBotChallenge 模型
type DuelBotChallenge struct {
	models.Record
	Id                              int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Zone                            string `bns:"zone;required:true;max:0" json:"zone" xml:"zone,attr"`
	Alias                           string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Group                           string `bns:"group;max:0" json:"group" xml:"group,attr"`
	RequiredLevel                   int8 `bns:"required-level;max:100;default:0" json:"required-level" xml:"required-level,attr"`
	RequiredMasteryLevel            int8 `bns:"required-mastery-level;max:100;default:0" json:"required-mastery-level" xml:"required-mastery-level,attr"`
	RequiredPrecedingQuest          []string `bns:"required-preceding-quest;repeat:3;max:0" json:"required-preceding-quest" xml:"required-preceding-quest,attr"`
	RequiredPrecedingQuestCheck     DuelBotChallengeRequiredPrecedingQuestCheck `bns:"required-preceding-quest-check;max:0;default:and" json:"required-preceding-quest-check" xml:"required-preceding-quest-check,attr"`
	RecommendAttackPower            int16 `bns:"recommend-attack-power;max:9999;default:0" json:"recommend-attack-power" xml:"recommend-attack-power,attr"`
	StandardGearWeapon              string `bns:"standard-gear-weapon;required:true;max:0" json:"standard-gear-weapon" xml:"standard-gear-weapon,attr"`
	DuelBotSpawnDelay               string `bns:"duel-bot-spawn-delay;max:3600000;default:0" json:"duel-bot-spawn-delay" xml:"duel-bot-spawn-delay,attr"`
	ReadyDuration                   string `bns:"ready-duration;max:3600000;default:0" json:"ready-duration" xml:"ready-duration,attr"`
	FloorTimeoutDurationSecond      int16 `bns:"floor-timeout-duration-second;max:3600;default:0" json:"floor-timeout-duration-second" xml:"floor-timeout-duration-second,attr"`
	FinishTimeSection               []int16 `bns:"finish-time-section;repeat:10;max:3600;default:0" json:"finish-time-section" xml:"finish-time-section,attr"`
	FinishTimeSectionFloorSetup     []int16 `bns:"finish-time-section-floor-setup;repeat:10;max:10;default:0" json:"finish-time-section-floor-setup" xml:"finish-time-section-floor-setup,attr"`
	MaxFloor                        int16 `bns:"max-floor;max:200;default:0" json:"max-floor" xml:"max-floor,attr"`
	CardSelectDelayDuration         string `bns:"card-select-delay-duration;max:3600000;default:0" json:"card-select-delay-duration" xml:"card-select-delay-duration,attr"`
	ChangeFloorDelayDuration        string `bns:"change-floor-delay-duration;max:3600000;default:0" json:"change-floor-delay-duration" xml:"change-floor-delay-duration,attr"`
	ChangeFloorKismetName           []string `bns:"change-floor-kismet-name;repeat:10;max:50" json:"change-floor-kismet-name" xml:"change-floor-kismet-name,attr"`
	ChangeFloorShowName             []string `bns:"change-floor-show-name;repeat:10;max:50" json:"change-floor-show-name" xml:"change-floor-show-name,attr"`
	ResultShowDelayDuration         string `bns:"result-show-delay-duration;max:3600000;default:0" json:"result-show-delay-duration" xml:"result-show-delay-duration,attr"`
	BladeMasterFloorKismetName      string `bns:"blade-master-floor-kismet-name;max:50" json:"blade-master-floor-kismet-name" xml:"blade-master-floor-kismet-name,attr"`
	KungFuFighterFloorKismetName    string `bns:"kung-fu-fighter-floor-kismet-name;max:50" json:"kung-fu-fighter-floor-kismet-name" xml:"kung-fu-fighter-floor-kismet-name,attr"`
	ForceMasterFloorKismetName      string `bns:"force-master-floor-kismet-name;max:50" json:"force-master-floor-kismet-name" xml:"force-master-floor-kismet-name,attr"`
	DestroyerFloorKismetName        string `bns:"destroyer-floor-kismet-name;max:50" json:"destroyer-floor-kismet-name" xml:"destroyer-floor-kismet-name,attr"`
	SummonerFloorKismetName         string `bns:"summoner-floor-kismet-name;max:50" json:"summoner-floor-kismet-name" xml:"summoner-floor-kismet-name,attr"`
	AssassinFloorKismetName         string `bns:"assassin-floor-kismet-name;max:50" json:"assassin-floor-kismet-name" xml:"assassin-floor-kismet-name,attr"`
	SwordMasterFloorKismetName      string `bns:"sword-master-floor-kismet-name;max:50" json:"sword-master-floor-kismet-name" xml:"sword-master-floor-kismet-name,attr"`
	WarlockFloorKismetName          string `bns:"warlock-floor-kismet-name;max:50" json:"warlock-floor-kismet-name" xml:"warlock-floor-kismet-name,attr"`
	SoulFighterFloorKismetName      string `bns:"soul-fighter-floor-kismet-name;max:50" json:"soul-fighter-floor-kismet-name" xml:"soul-fighter-floor-kismet-name,attr"`
	ShooterFloorKismetName          string `bns:"shooter-floor-kismet-name;max:50" json:"shooter-floor-kismet-name" xml:"shooter-floor-kismet-name,attr"`
	WarriorFloorKismetName          string `bns:"warrior-floor-kismet-name;max:50" json:"warrior-floor-kismet-name" xml:"warrior-floor-kismet-name,attr"`
	ArcherFloorKismetName           string `bns:"archer-floor-kismet-name;max:50" json:"archer-floor-kismet-name" xml:"archer-floor-kismet-name,attr"`
	SpearMasterFloorKismetName      string `bns:"spear-master-floor-kismet-name;max:50" json:"spear-master-floor-kismet-name" xml:"spear-master-floor-kismet-name,attr"`
	ThundererFloorKismetName        string `bns:"thunderer-floor-kismet-name;max:50" json:"thunderer-floor-kismet-name" xml:"thunderer-floor-kismet-name,attr"`
	DualBladerFloorKismetName       string `bns:"dual-blader-floor-kismet-name;max:50" json:"dual-blader-floor-kismet-name" xml:"dual-blader-floor-kismet-name,attr"`
	BardFloorKismetName             string `bns:"bard-floor-kismet-name;max:50" json:"bard-floor-kismet-name" xml:"bard-floor-kismet-name,attr"`
	CountdownSoundName              string `bns:"countdown-sound-name;max:50" json:"countdown-sound-name" xml:"countdown-sound-name,attr"`
	Name2                           string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	DungeonName2                    string `bns:"dungeon-name2;required:true;max:0" json:"dungeon-name2" xml:"dungeon-name2,attr"`
	DungeonDesc                     string `bns:"dungeon-desc;required:true;max:0" json:"dungeon-desc" xml:"dungeon-desc,attr"`
	ArenaMinimap                    string `bns:"arena-minimap;max:70" json:"arena-minimap" xml:"arena-minimap,attr"`
	RewardSummary                   string `bns:"reward-summary;max:0" json:"reward-summary" xml:"reward-summary,attr"`
	UiTextGrade                     int8 `bns:"ui-text-grade;min:-128;max:8;default:0" json:"ui-text-grade" xml:"ui-text-grade,attr"`
	RecommandLevelMin               int8 `bns:"recommand-level-min;min:-128;max:127;default:0" json:"recommand-level-min" xml:"recommand-level-min,attr"`
	RecommandLevelMax               int8 `bns:"recommand-level-max;min:-128;max:127;default:0" json:"recommand-level-max" xml:"recommand-level-max,attr"`
	RecommandMasteryLevelMin        int8 `bns:"recommand-mastery-level-min;min:-128;max:127;default:0" json:"recommand-mastery-level-min" xml:"recommand-mastery-level-min,attr"`
	RecommandMasteryLevelMax        int8 `bns:"recommand-mastery-level-max;min:-128;max:127;default:0" json:"recommand-mastery-level-max" xml:"recommand-mastery-level-max,attr"`
	DisplayQuests                   []string `bns:"display-quests;repeat:12;max:0" json:"display-quests" xml:"display-quests,attr"`
	Tactic                          string `bns:"tactic;max:0" json:"tactic" xml:"tactic,attr"`
	RecommendAlias                  string `bns:"recommend-alias;max:0" json:"recommend-alias" xml:"recommend-alias,attr"`
	DuelBotChallengeTimeAttackMode  DuelBotChallengeTimeAttackMode `bns:"time-attack-mode" json:"time-attack-mode" xml:"time-attack-mode"`
	DuelBotChallengeRoundMode       DuelBotChallengeRoundMode `bns:"round-mode" json:"round-mode" xml:"round-mode"`
}

// 指定表名
func (DuelBotChallenge) TableName() string {
	return "DuelBotChallengeData.xml"
}

// 指定版本
func (DuelBotChallenge) TableVersion() string {
	return "0.41"
}


// DuelBotChallengeRequiredPrecedingQuestCheck 枚举类型定义
type DuelBotChallengeRequiredPrecedingQuestCheck string

const (
	DuelBotChallengeRequiredPrecedingQuestCheck_AND DuelBotChallengeRequiredPrecedingQuestCheck = "and"
	DuelBotChallengeRequiredPrecedingQuestCheck_OR DuelBotChallengeRequiredPrecedingQuestCheck = "or"
)

func (t *DuelBotChallengeRequiredPrecedingQuestCheck) UnmarshalText(text []byte) error {
	*t = DuelBotChallengeRequiredPrecedingQuestCheck(string(text))
	return nil
}


// DuelBotChallengeTimeAttackMode 子结构
type DuelBotChallengeTimeAttackMode struct {
	TotalTimeoutDurationSecond  int16 `bns:"total-timeout-duration-second;max:3600;default:0" json:"total-timeout-duration-second" xml:"total-timeout-duration-second,attr"`
}

// DuelBotChallengeRoundMode 子结构
type DuelBotChallengeRoundMode struct {
	TotalRound  int8 `bns:"total-round;min:1;max:20;default:5" json:"total-round" xml:"total-round,attr"`
}
