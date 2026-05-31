package game

import (
	"bnszs-data/models"
)

// Arenaportal 模型
type Arenaportal struct {
	models.Record
	Alias                    string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Faction                  []string `bns:"faction;repeat:2;max:0" json:"faction" xml:"faction,attr"`
	RequiredQuestCheck       ArenaportalRequiredQuestCheck `bns:"required-quest-check;max:0;default:and" json:"required-quest-check" xml:"required-quest-check,attr"`
	RequiredQuest            []string `bns:"required-quest;repeat:6;max:0" json:"required-quest" xml:"required-quest,attr"`
	RequiredMinLevel         int8 `bns:"required-min-level;required:true;max:127" json:"required-min-level" xml:"required-min-level,attr"`
	RequiredMinFactionLevel  int16 `bns:"required-min-faction-level;required:true;max:32767" json:"required-min-faction-level" xml:"required-min-faction-level,attr"`
	Zone                     string `bns:"zone;required:true;max:0" json:"zone" xml:"zone,attr"`
	PositionX                float32 `bns:"position-x;max:0;default:0.0" json:"position-x" xml:"position-x,attr"`
	PositionY                float32 `bns:"position-y;max:0;default:0.0" json:"position-y" xml:"position-y,attr"`
	ArenaportalDuel          ArenaportalDuel `bns:"duel" json:"duel" xml:"duel"`
	ArenaportalDungeon       ArenaportalDungeon `bns:"dungeon" json:"dungeon" xml:"dungeon"`
	ArenaportalPublicRaid    ArenaportalPublicRaid `bns:"public-raid" json:"public-raid" xml:"public-raid"`
}

// 指定表名
func (Arenaportal) TableName() string {
	return "ArenaportalData.xml"
}

// 指定版本
func (Arenaportal) TableVersion() string {
	return "6.0"
}


// ArenaportalRequiredQuestCheck 枚举类型定义
type ArenaportalRequiredQuestCheck string

const (
	ArenaportalRequiredQuestCheck_AND ArenaportalRequiredQuestCheck = "and"
	ArenaportalRequiredQuestCheck_OR ArenaportalRequiredQuestCheck = "or"
)

func (t *ArenaportalRequiredQuestCheck) UnmarshalText(text []byte) error {
	*t = ArenaportalRequiredQuestCheck(string(text))
	return nil
}


// ArenaportalDuel 子结构
type ArenaportalDuel struct {
	DeathMatch1vs1     []string `bns:"death-match-1vs1;repeat:4;max:0" json:"death-match-1vs1" xml:"death-match-1vs1,attr"`
	DeathMatchUnrated  []string `bns:"death-match-unrated;repeat:4;max:0" json:"death-match-unrated" xml:"death-match-unrated,attr"`
	TagMatch3vs3       []string `bns:"tag-match-3vs3;repeat:4;max:0" json:"tag-match-3vs3" xml:"tag-match-3vs3,attr"`
	TagMatchUnrated    []string `bns:"tag-match-unrated;repeat:4;max:0" json:"tag-match-unrated" xml:"tag-match-unrated,attr"`
}

// ArenaportalDungeon 子结构
type ArenaportalDungeon struct {
	SealedDungeon  bool `bns:"sealed-dungeon;max:0;default:n" json:"sealed-dungeon" xml:"sealed-dungeon,attr"`
}

// ArenaportalPublicRaid 子结构
type ArenaportalPublicRaid struct {
	PublicRaidMode  ArenaportalPublicRaidPublicRaidMode `bns:"public-raid-mode;required:true;max:0" json:"public-raid-mode" xml:"public-raid-mode,attr"`
	PublicRaid      string `bns:"public-raid;max:0" json:"public-raid" xml:"public-raid,attr"`
}

// ArenaportalPublicRaidPublicRaidMode 枚举类型定义
type ArenaportalPublicRaidPublicRaidMode string

const (
	ArenaportalPublicRaidPublicRaidMode_PUBLIC_RAID_1 ArenaportalPublicRaidPublicRaidMode = "public-raid-1"
	ArenaportalPublicRaidPublicRaidMode_PUBLIC_RAID_2 ArenaportalPublicRaidPublicRaidMode = "public-raid-2"
	ArenaportalPublicRaidPublicRaidMode_PUBLIC_RAID_2_PARTY_MODE ArenaportalPublicRaidPublicRaidMode = "public-raid-2-party-mode"
	ArenaportalPublicRaidPublicRaidMode_PUBLIC_RAID_2_CHAMPIONSHIP ArenaportalPublicRaidPublicRaidMode = "public-raid-2-championship"
	ArenaportalPublicRaidPublicRaidMode_PUBLIC_RAID_2_PARTY_MODE_CHAMPIONSHIP ArenaportalPublicRaidPublicRaidMode = "public-raid-2-party-mode-championship"
	ArenaportalPublicRaidPublicRaidMode_PUBLIC_RAID_3 ArenaportalPublicRaidPublicRaidMode = "public-raid-3"
	ArenaportalPublicRaidPublicRaidMode_PUBLIC_RAID_4 ArenaportalPublicRaidPublicRaidMode = "public-raid-4"
	ArenaportalPublicRaidPublicRaidMode_PUBLIC_RAID_5 ArenaportalPublicRaidPublicRaidMode = "public-raid-5"
	ArenaportalPublicRaidPublicRaidMode_INTER_BATTLE_FIELD ArenaportalPublicRaidPublicRaidMode = "inter-battle-field"
	ArenaportalPublicRaidPublicRaidMode_GUERRILLA_EVENT ArenaportalPublicRaidPublicRaidMode = "guerrilla-event"
)

func (t *ArenaportalPublicRaidPublicRaidMode) UnmarshalText(text []byte) error {
	*t = ArenaportalPublicRaidPublicRaidMode(string(text))
	return nil
}

