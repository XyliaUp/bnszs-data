package game

import (
	"bnszs-data/models"
)

// GuildCombat 模型
type GuildCombat struct {
	models.Record
	Alias                        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	SeasonType                   GuildCombatSeasonType `bns:"season-type;key:true;required:true;max:0" json:"season-type" xml:"season-type,attr"`
	RequiredLevel                int8 `bns:"required-level;required:true;max:127" json:"required-level" xml:"required-level,attr"`
	RequiredMasteryLevel         int16 `bns:"required-mastery-level;required:true;max:32767" json:"required-mastery-level" xml:"required-mastery-level,attr"`
	AvailableMatchingWeeklyTime  string `bns:"available-matching-weekly-time;max:0" json:"available-matching-weekly-time" xml:"available-matching-weekly-time,attr"`
	PartyBattlePointBonusRate    int16 `bns:"party-battle-point-bonus-rate;max:1000;default:0" json:"party-battle-point-bonus-rate" xml:"party-battle-point-bonus-rate,attr"`
}

// 指定表名
func (GuildCombat) TableName() string {
	return "GuildCombatData.xml"
}

// 指定版本
func (GuildCombat) TableVersion() string {
	return "1.0"
}


// GuildCombatSeasonType 枚举类型定义
type GuildCombatSeasonType string

const (
	GuildCombatSeasonType_INVALID GuildCombatSeasonType = "invalid"
	GuildCombatSeasonType_DUEL_DEATH_MATCH_1VS1 GuildCombatSeasonType = "duel-death-match-1vs1"
	GuildCombatSeasonType_DUEL_DEATH_MATCH_3VS3 GuildCombatSeasonType = "duel-death-match-3vs3"
	GuildCombatSeasonType_DUEL_TAG_MATCH_3VS3 GuildCombatSeasonType = "duel-tag-match-3vs3"
	GuildCombatSeasonType_PARTY_BATTLE_OCCUPATION_WAR GuildCombatSeasonType = "party-battle-occupation-war"
	GuildCombatSeasonType_SOLO_DUNGEON_1_BEST_RECORD GuildCombatSeasonType = "solo-dungeon-1-best-record"
	GuildCombatSeasonType_INFINITE_TOWER_BEST_RECORD GuildCombatSeasonType = "infinite-tower-best-record"
	GuildCombatSeasonType_PARTY_BATTLE_CAPTURE_THE_FLAG GuildCombatSeasonType = "party-battle-capture-the-flag"
	GuildCombatSeasonType_GUILD_COMBAT GuildCombatSeasonType = "guild-combat"
	GuildCombatSeasonType_SOLO_DUNGEON_2_BEST_RECORD GuildCombatSeasonType = "solo-dungeon-2-best-record"
	GuildCombatSeasonType_INGAME_CHAMPIONSHIP_DUEL_DEATH_MATCH_1VS1 GuildCombatSeasonType = "ingame-championship-duel-death-match-1vs1"
	GuildCombatSeasonType_INGAME_CHAMPIONSHIP_DUEL_TAG_MATCH_3VS3 GuildCombatSeasonType = "ingame-championship-duel-tag-match-3vs3"
	GuildCombatSeasonType_PARTY_BATTLE_LEAD_THE_BALL GuildCombatSeasonType = "party-battle-lead-the-ball"
	GuildCombatSeasonType_CHALLENGE_PARTY_BEST_RECORD GuildCombatSeasonType = "challenge-party-best-record"
	GuildCombatSeasonType_BATTLE_ROYAL_FREE_FOR_ALL GuildCombatSeasonType = "battle-royal-free-for-all"
	GuildCombatSeasonType_BATTLE_ROYAL_FREE_FOR_ALL_PARTY GuildCombatSeasonType = "battle-royal-free-for-all-party"
	GuildCombatSeasonType_MASTERY_EXP_BEST_RECORD GuildCombatSeasonType = "mastery-exp-best-record"
	GuildCombatSeasonType_SEALED_DUNGEON_TOTAL GuildCombatSeasonType = "sealed-dungeon-total"
	GuildCombatSeasonType_SEALED_DUNGEON_1 GuildCombatSeasonType = "sealed-dungeon-1"
	GuildCombatSeasonType_SEALED_DUNGEON_2 GuildCombatSeasonType = "sealed-dungeon-2"
	GuildCombatSeasonType_SEALED_DUNGEON_3 GuildCombatSeasonType = "sealed-dungeon-3"
	GuildCombatSeasonType_SEALED_DUNGEON_4 GuildCombatSeasonType = "sealed-dungeon-4"
	GuildCombatSeasonType_SEALED_DUNGEON_5 GuildCombatSeasonType = "sealed-dungeon-5"
	GuildCombatSeasonType_SEALED_DUNGEON_6 GuildCombatSeasonType = "sealed-dungeon-6"
	GuildCombatSeasonType_WAVE_DUNGEON_1 GuildCombatSeasonType = "wave-dungeon-1"
	GuildCombatSeasonType_WAVE_DUNGEON_2 GuildCombatSeasonType = "wave-dungeon-2"
	GuildCombatSeasonType_SOLO_DUNGEON_3_BEST_RECORD GuildCombatSeasonType = "solo-dungeon-3-best-record"
	GuildCombatSeasonType_SOLO_DUNGEON_4_BEST_RECORD GuildCombatSeasonType = "solo-dungeon-4-best-record"
	GuildCombatSeasonType_SOLO_DUNGEON_5_BEST_RECORD GuildCombatSeasonType = "solo-dungeon-5-best-record"
	GuildCombatSeasonType_TIER_TOTAL GuildCombatSeasonType = "tier-total"
	GuildCombatSeasonType_HYPER_RACING_GAME GuildCombatSeasonType = "hyper-racing-game"
	GuildCombatSeasonType_DUEL_NPC_CHALLENGE GuildCombatSeasonType = "duel-npc-challenge"
)

func (t *GuildCombatSeasonType) UnmarshalText(text []byte) error {
	*t = GuildCombatSeasonType(string(text))
	return nil
}

