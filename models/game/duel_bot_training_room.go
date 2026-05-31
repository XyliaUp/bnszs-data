package game

import (
	"bnszs-data/models"
)

// DuelBotTrainingRoom 模型
type DuelBotTrainingRoom struct {
	models.Record
	Id                            int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Zone                          string `bns:"zone;required:true;max:0" json:"zone" xml:"zone,attr"`
	Alias                         string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Group                         string `bns:"group;max:0" json:"group" xml:"group,attr"`
	RequiredLevel                 int8 `bns:"required-level;max:100;default:0" json:"required-level" xml:"required-level,attr"`
	RequiredMasteryLevel          int8 `bns:"required-mastery-level;max:100;default:0" json:"required-mastery-level" xml:"required-mastery-level,attr"`
	RequiredPrecedingQuest        []string `bns:"required-preceding-quest;repeat:3;max:0" json:"required-preceding-quest" xml:"required-preceding-quest,attr"`
	RequiredPrecedingQuestCheck   DuelBotTrainingRoomRequiredPrecedingQuestCheck `bns:"required-preceding-quest-check;max:0;default:and" json:"required-preceding-quest-check" xml:"required-preceding-quest-check,attr"`
	MatchSelectDelayDuration      string `bns:"match-select-delay-duration;max:3600000;default:0" json:"match-select-delay-duration" xml:"match-select-delay-duration,attr"`
	SpawnKismetDelayDuration      string `bns:"spawn-kismet-delay-duration;max:3600000;default:0" json:"spawn-kismet-delay-duration" xml:"spawn-kismet-delay-duration,attr"`
	FinishDelayDuration           string `bns:"finish-delay-duration;max:3600000;default:0" json:"finish-delay-duration" xml:"finish-delay-duration,attr"`
	BladeMasterSpawnKismetName    string `bns:"blade-master-spawn-kismet-name;max:50" json:"blade-master-spawn-kismet-name" xml:"blade-master-spawn-kismet-name,attr"`
	KungFuFighterSpawnKismetName  string `bns:"kung-fu-fighter-spawn-kismet-name;max:50" json:"kung-fu-fighter-spawn-kismet-name" xml:"kung-fu-fighter-spawn-kismet-name,attr"`
	ForceMasterSpawnKismetName    string `bns:"force-master-spawn-kismet-name;max:50" json:"force-master-spawn-kismet-name" xml:"force-master-spawn-kismet-name,attr"`
	DestroyerSpawnKismetName      string `bns:"destroyer-spawn-kismet-name;max:50" json:"destroyer-spawn-kismet-name" xml:"destroyer-spawn-kismet-name,attr"`
	SummonerSpawnKismetName       string `bns:"summoner-spawn-kismet-name;max:50" json:"summoner-spawn-kismet-name" xml:"summoner-spawn-kismet-name,attr"`
	AssassinSpawnKismetName       string `bns:"assassin-spawn-kismet-name;max:50" json:"assassin-spawn-kismet-name" xml:"assassin-spawn-kismet-name,attr"`
	SwordMasterSpawnKismetName    string `bns:"sword-master-spawn-kismet-name;max:50" json:"sword-master-spawn-kismet-name" xml:"sword-master-spawn-kismet-name,attr"`
	WarlockSpawnKismetName        string `bns:"warlock-spawn-kismet-name;max:50" json:"warlock-spawn-kismet-name" xml:"warlock-spawn-kismet-name,attr"`
	SoulFighterSpawnKismetName    string `bns:"soul-fighter-spawn-kismet-name;max:50" json:"soul-fighter-spawn-kismet-name" xml:"soul-fighter-spawn-kismet-name,attr"`
	ShooterSpawnKismetName        string `bns:"shooter-spawn-kismet-name;max:50" json:"shooter-spawn-kismet-name" xml:"shooter-spawn-kismet-name,attr"`
	WarriorSpawnKismetName        string `bns:"warrior-spawn-kismet-name;max:50" json:"warrior-spawn-kismet-name" xml:"warrior-spawn-kismet-name,attr"`
	ArcherSpawnKismetName         string `bns:"archer-spawn-kismet-name;max:50" json:"archer-spawn-kismet-name" xml:"archer-spawn-kismet-name,attr"`
	SpearMasterSpawnKismetName    string `bns:"spear-master-spawn-kismet-name;max:50" json:"spear-master-spawn-kismet-name" xml:"spear-master-spawn-kismet-name,attr"`
	ThundererSpawnKismetName      string `bns:"thunderer-spawn-kismet-name;max:50" json:"thunderer-spawn-kismet-name" xml:"thunderer-spawn-kismet-name,attr"`
	DualBladerSpawnKismetName     string `bns:"dual-blader-spawn-kismet-name;max:50" json:"dual-blader-spawn-kismet-name" xml:"dual-blader-spawn-kismet-name,attr"`
	BardSpawnKismetName           string `bns:"bard-spawn-kismet-name;max:50" json:"bard-spawn-kismet-name" xml:"bard-spawn-kismet-name,attr"`
	TimeoutDurationSecond         int16 `bns:"timeout-duration-second;max:3600;default:0" json:"timeout-duration-second" xml:"timeout-duration-second,attr"`
	AchievementTimeLimitSecond    []int16 `bns:"achievement-time-limit-second;repeat:2;max:3600;default:0" json:"achievement-time-limit-second" xml:"achievement-time-limit-second,attr"`
	UiTextGrade                   int8 `bns:"ui-text-grade;min:-128;max:8;default:0" json:"ui-text-grade" xml:"ui-text-grade,attr"`
	DungeonName2                  string `bns:"dungeon-name2;required:true;max:0" json:"dungeon-name2" xml:"dungeon-name2,attr"`
	DungeonDesc                   string `bns:"dungeon-desc;required:true;max:0" json:"dungeon-desc" xml:"dungeon-desc,attr"`
	ArenaMinimap                  string `bns:"arena-minimap;max:70" json:"arena-minimap" xml:"arena-minimap,attr"`
	RewardSummary                 string `bns:"reward-summary;max:0" json:"reward-summary" xml:"reward-summary,attr"`
	RecommandLevelMin             int8 `bns:"recommand-level-min;min:-128;max:127;default:0" json:"recommand-level-min" xml:"recommand-level-min,attr"`
	RecommandLevelMax             int8 `bns:"recommand-level-max;min:-128;max:127;default:0" json:"recommand-level-max" xml:"recommand-level-max,attr"`
	RecommandMasteryLevelMin      int8 `bns:"recommand-mastery-level-min;min:-128;max:127;default:0" json:"recommand-mastery-level-min" xml:"recommand-mastery-level-min,attr"`
	RecommandMasteryLevelMax      int8 `bns:"recommand-mastery-level-max;min:-128;max:127;default:0" json:"recommand-mastery-level-max" xml:"recommand-mastery-level-max,attr"`
	RecommendAttackPower          int16 `bns:"recommend-attack-power;max:9999;default:0" json:"recommend-attack-power" xml:"recommend-attack-power,attr"`
	StandardGearWeapon            string `bns:"standard-gear-weapon;required:true;max:0" json:"standard-gear-weapon" xml:"standard-gear-weapon,attr"`
	DisplayQuests                 []string `bns:"display-quests;repeat:12;max:0" json:"display-quests" xml:"display-quests,attr"`
	Tactic                        string `bns:"tactic;max:0" json:"tactic" xml:"tactic,attr"`
	RecommendAlias                string `bns:"recommend-alias;max:0" json:"recommend-alias" xml:"recommend-alias,attr"`
}

// 指定表名
func (DuelBotTrainingRoom) TableName() string {
	return "DuelBotTrainingRoomData.xml"
}

// 指定版本
func (DuelBotTrainingRoom) TableVersion() string {
	return "0.12"
}


// DuelBotTrainingRoomRequiredPrecedingQuestCheck 枚举类型定义
type DuelBotTrainingRoomRequiredPrecedingQuestCheck string

const (
	DuelBotTrainingRoomRequiredPrecedingQuestCheck_AND DuelBotTrainingRoomRequiredPrecedingQuestCheck = "and"
	DuelBotTrainingRoomRequiredPrecedingQuestCheck_OR DuelBotTrainingRoomRequiredPrecedingQuestCheck = "or"
)

func (t *DuelBotTrainingRoomRequiredPrecedingQuestCheck) UnmarshalText(text []byte) error {
	*t = DuelBotTrainingRoomRequiredPrecedingQuestCheck(string(text))
	return nil
}

