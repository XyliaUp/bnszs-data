package game

import (
	"bnszs-data/models"
)

// Interdungeonlist 模型
type Interdungeonlist struct {
	models.Record
	Id                            int16 `bns:"id;key:true;required:true;min:-32768;max:32767" json:"id" xml:"id,attr"`
	Alias                         string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Dungeon                       string `bns:"dungeon;max:0" json:"dungeon" xml:"dungeon,attr"`
	Cave                          string `bns:"cave;max:0" json:"cave" xml:"cave,attr"`
	PartyBattleField              string `bns:"party-battle-field;max:0" json:"party-battle-field" xml:"party-battle-field,attr"`
	PublicRaid                    string `bns:"public-raid;max:0" json:"public-raid" xml:"public-raid,attr"`
	BattleRoyalField              string `bns:"battle-royal-field;max:0" json:"battle-royal-field" xml:"battle-royal-field,attr"`
	SealedDungeon                 string `bns:"sealed-dungeon;max:0" json:"sealed-dungeon" xml:"sealed-dungeon,attr"`
	DuelNpcChallenge              string `bns:"duel-npc-challenge;max:0" json:"duel-npc-challenge" xml:"duel-npc-challenge,attr"`
	RequiredCompleteQuest         []string `bns:"required-complete-quest;repeat:2;max:0" json:"required-complete-quest" xml:"required-complete-quest,attr"`
	RequiredCompleteQuestCheck    InterdungeonlistRequiredCompleteQuestCheck `bns:"required-complete-quest-check;max:0;default:and" json:"required-complete-quest-check" xml:"required-complete-quest-check,attr"`
	UseDifficultyType             []bool `bns:"use-difficulty-type;repeat:3;max:0;default:n" json:"use-difficulty-type" xml:"use-difficulty-type,attr"`
	UseChatFilter                 bool `bns:"use-chat-filter;max:0;default:n" json:"use-chat-filter" xml:"use-chat-filter,attr"`
	QuestMissionStep              int8 `bns:"quest-mission-step;min:-128;max:127;default:-1" json:"quest-mission-step" xml:"quest-mission-step,attr"`
	UseGuildCombat                bool `bns:"use-guild-combat;max:0;default:n" json:"use-guild-combat" xml:"use-guild-combat,attr"`
	UsePcContentsTypeDungeon      bool `bns:"use-pc-contents-type-dungeon;max:0;default:n" json:"use-pc-contents-type-dungeon" xml:"use-pc-contents-type-dungeon,attr"`
	SkipMatchRequiredMemberCount  int8 `bns:"skip-match-required-member-count;min:1;max:127;default:2" json:"skip-match-required-member-count" xml:"skip-match-required-member-count,attr"`
	RepresentativeSmallImageset   string `bns:"representative-small-imageset;max:256" json:"representative-small-imageset" xml:"representative-small-imageset,attr"`
	RepresentativeLargeImageset   string `bns:"representative-large-imageset;max:256" json:"representative-large-imageset" xml:"representative-large-imageset,attr"`
	FirstClearType                InterdungeonlistFirstClearType `bns:"first-clear-type;max:0;default:none" json:"first-clear-type" xml:"first-clear-type,attr"`
}

// 指定表名
func (Interdungeonlist) TableName() string {
	return "InterdungeonlistData.xml"
}

// 指定版本
func (Interdungeonlist) TableVersion() string {
	return "5.0"
}


// InterdungeonlistRequiredCompleteQuestCheck 枚举类型定义
type InterdungeonlistRequiredCompleteQuestCheck string

const (
	InterdungeonlistRequiredCompleteQuestCheck_AND InterdungeonlistRequiredCompleteQuestCheck = "and"
	InterdungeonlistRequiredCompleteQuestCheck_OR InterdungeonlistRequiredCompleteQuestCheck = "or"
)

func (t *InterdungeonlistRequiredCompleteQuestCheck) UnmarshalText(text []byte) error {
	*t = InterdungeonlistRequiredCompleteQuestCheck(string(text))
	return nil
}


// InterdungeonlistFirstClearType 枚举类型定义
type InterdungeonlistFirstClearType string

const (
	InterdungeonlistFirstClearType_NONE InterdungeonlistFirstClearType = "none"
	InterdungeonlistFirstClearType_SEALED_DUNGEON InterdungeonlistFirstClearType = "sealed-dungeon"
	InterdungeonlistFirstClearType_DUEL_NPC_CHALLENGE InterdungeonlistFirstClearType = "duel-npc-challenge"
)

func (t *InterdungeonlistFirstClearType) UnmarshalText(text []byte) error {
	*t = InterdungeonlistFirstClearType(string(text))
	return nil
}

