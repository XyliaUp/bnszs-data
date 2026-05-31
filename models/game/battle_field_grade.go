package game

import (
	"bnszs-data/models"
)

// BattleFieldGrade 模型
type BattleFieldGrade struct {
	models.Record
	SeasonType             BattleFieldGradeSeasonType `bns:"season-type;key:true;required:true;max:0" json:"season-type" xml:"season-type,attr"`
	Grade                  int8 `bns:"grade;key:true;required:true;min:1;max:127" json:"grade" xml:"grade,attr"`
	Score                  int32 `bns:"score;required:true" json:"score" xml:"score,attr"`
	PointBonusPercent      int16 `bns:"point-bonus-percent;max:32767;default:0" json:"point-bonus-percent" xml:"point-bonus-percent,attr"`
	Name2                  string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	Icon                   models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
	MediumIcon             models.Icon `bns:"medium-icon;max:32767" json:"medium-icon" xml:"medium-icon,attr"`
	SmallIcon              models.Icon `bns:"small-icon;max:32767" json:"small-icon" xml:"small-icon,attr"`
	ExtrasmallIcon         models.Icon `bns:"extrasmall-icon;max:32767" json:"extrasmall-icon" xml:"extrasmall-icon,attr"`
	GradeLevelUpMessage    string `bns:"grade-level-up-message;max:0" json:"grade-level-up-message" xml:"grade-level-up-message,attr"`
	GradeLevelDownMessage  string `bns:"grade-level-down-message;max:0" json:"grade-level-down-message" xml:"grade-level-down-message,attr"`
}

// 指定表名
func (BattleFieldGrade) TableName() string {
	return "BattleFieldGradeData.xml"
}

// 指定版本
func (BattleFieldGrade) TableVersion() string {
	return "1.0"
}


// BattleFieldGradeSeasonType 枚举类型定义
type BattleFieldGradeSeasonType string

const (
	BattleFieldGradeSeasonType_INVALID BattleFieldGradeSeasonType = "invalid"
	BattleFieldGradeSeasonType_DUEL_DEATH_MATCH_1VS1 BattleFieldGradeSeasonType = "duel-death-match-1vs1"
	BattleFieldGradeSeasonType_DUEL_DEATH_MATCH_3VS3 BattleFieldGradeSeasonType = "duel-death-match-3vs3"
	BattleFieldGradeSeasonType_DUEL_TAG_MATCH_3VS3 BattleFieldGradeSeasonType = "duel-tag-match-3vs3"
	BattleFieldGradeSeasonType_PARTY_BATTLE_OCCUPATION_WAR BattleFieldGradeSeasonType = "party-battle-occupation-war"
	BattleFieldGradeSeasonType_SOLO_DUNGEON_1_BEST_RECORD BattleFieldGradeSeasonType = "solo-dungeon-1-best-record"
	BattleFieldGradeSeasonType_INFINITE_TOWER_BEST_RECORD BattleFieldGradeSeasonType = "infinite-tower-best-record"
	BattleFieldGradeSeasonType_PARTY_BATTLE_CAPTURE_THE_FLAG BattleFieldGradeSeasonType = "party-battle-capture-the-flag"
	BattleFieldGradeSeasonType_GUILD_COMBAT BattleFieldGradeSeasonType = "guild-combat"
	BattleFieldGradeSeasonType_SOLO_DUNGEON_2_BEST_RECORD BattleFieldGradeSeasonType = "solo-dungeon-2-best-record"
	BattleFieldGradeSeasonType_INGAME_CHAMPIONSHIP_DUEL_DEATH_MATCH_1VS1 BattleFieldGradeSeasonType = "ingame-championship-duel-death-match-1vs1"
	BattleFieldGradeSeasonType_INGAME_CHAMPIONSHIP_DUEL_TAG_MATCH_3VS3 BattleFieldGradeSeasonType = "ingame-championship-duel-tag-match-3vs3"
	BattleFieldGradeSeasonType_PARTY_BATTLE_LEAD_THE_BALL BattleFieldGradeSeasonType = "party-battle-lead-the-ball"
	BattleFieldGradeSeasonType_CHALLENGE_PARTY_BEST_RECORD BattleFieldGradeSeasonType = "challenge-party-best-record"
	BattleFieldGradeSeasonType_BATTLE_ROYAL_FREE_FOR_ALL BattleFieldGradeSeasonType = "battle-royal-free-for-all"
	BattleFieldGradeSeasonType_BATTLE_ROYAL_FREE_FOR_ALL_PARTY BattleFieldGradeSeasonType = "battle-royal-free-for-all-party"
	BattleFieldGradeSeasonType_MASTERY_EXP_BEST_RECORD BattleFieldGradeSeasonType = "mastery-exp-best-record"
	BattleFieldGradeSeasonType_SEALED_DUNGEON_TOTAL BattleFieldGradeSeasonType = "sealed-dungeon-total"
	BattleFieldGradeSeasonType_SEALED_DUNGEON_1 BattleFieldGradeSeasonType = "sealed-dungeon-1"
	BattleFieldGradeSeasonType_SEALED_DUNGEON_2 BattleFieldGradeSeasonType = "sealed-dungeon-2"
	BattleFieldGradeSeasonType_SEALED_DUNGEON_3 BattleFieldGradeSeasonType = "sealed-dungeon-3"
	BattleFieldGradeSeasonType_SEALED_DUNGEON_4 BattleFieldGradeSeasonType = "sealed-dungeon-4"
	BattleFieldGradeSeasonType_SEALED_DUNGEON_5 BattleFieldGradeSeasonType = "sealed-dungeon-5"
	BattleFieldGradeSeasonType_SEALED_DUNGEON_6 BattleFieldGradeSeasonType = "sealed-dungeon-6"
	BattleFieldGradeSeasonType_WAVE_DUNGEON_1 BattleFieldGradeSeasonType = "wave-dungeon-1"
	BattleFieldGradeSeasonType_WAVE_DUNGEON_2 BattleFieldGradeSeasonType = "wave-dungeon-2"
	BattleFieldGradeSeasonType_SOLO_DUNGEON_3_BEST_RECORD BattleFieldGradeSeasonType = "solo-dungeon-3-best-record"
	BattleFieldGradeSeasonType_SOLO_DUNGEON_4_BEST_RECORD BattleFieldGradeSeasonType = "solo-dungeon-4-best-record"
	BattleFieldGradeSeasonType_SOLO_DUNGEON_5_BEST_RECORD BattleFieldGradeSeasonType = "solo-dungeon-5-best-record"
	BattleFieldGradeSeasonType_TIER_TOTAL BattleFieldGradeSeasonType = "tier-total"
	BattleFieldGradeSeasonType_HYPER_RACING_GAME BattleFieldGradeSeasonType = "hyper-racing-game"
	BattleFieldGradeSeasonType_DUEL_NPC_CHALLENGE BattleFieldGradeSeasonType = "duel-npc-challenge"
)

func (t *BattleFieldGradeSeasonType) UnmarshalText(text []byte) error {
	*t = BattleFieldGradeSeasonType(string(text))
	return nil
}

