package game

import (
	"bnszs-data/models"
)

// DefaultRatingScoreGroup 模型
type DefaultRatingScoreGroup struct {
	models.Record
	SeasonContentsType  DefaultRatingScoreGroupSeasonContentsType `bns:"season-contents-type;key:true;required:true;max:0" json:"season-contents-type" xml:"season-contents-type,attr"`
	GroupId             int16 `bns:"group-id;key:true;required:true;min:1;max:10" json:"group-id" xml:"group-id,attr"`
	MinRatingScore      int32 `bns:"min-rating-score;required:true;min:-2147483647" json:"min-rating-score" xml:"min-rating-score,attr"`
	MaxRatingScore      int32 `bns:"max-rating-score;min:-2147483647" json:"max-rating-score" xml:"max-rating-score,attr"`
	DefaultRatingScore  int32 `bns:"default-rating-score;required:true;min:-2147483647" json:"default-rating-score" xml:"default-rating-score,attr"`
	IsPlacementTest     bool `bns:"is-placement-test;required:true;max:0" json:"is-placement-test" xml:"is-placement-test,attr"`
}

// 指定表名
func (DefaultRatingScoreGroup) TableName() string {
	return "DefaultRatingScoreGroupData.xml"
}

// 指定版本
func (DefaultRatingScoreGroup) TableVersion() string {
	return "1.0"
}


// DefaultRatingScoreGroupSeasonContentsType 枚举类型定义
type DefaultRatingScoreGroupSeasonContentsType string

const (
	DefaultRatingScoreGroupSeasonContentsType_INVALID DefaultRatingScoreGroupSeasonContentsType = "invalid"
	DefaultRatingScoreGroupSeasonContentsType_DUEL_DEATH_MATCH_1VS1 DefaultRatingScoreGroupSeasonContentsType = "duel-death-match-1vs1"
	DefaultRatingScoreGroupSeasonContentsType_DUEL_DEATH_MATCH_3VS3 DefaultRatingScoreGroupSeasonContentsType = "duel-death-match-3vs3"
	DefaultRatingScoreGroupSeasonContentsType_DUEL_TAG_MATCH_3VS3 DefaultRatingScoreGroupSeasonContentsType = "duel-tag-match-3vs3"
	DefaultRatingScoreGroupSeasonContentsType_PARTY_BATTLE_OCCUPATION_WAR DefaultRatingScoreGroupSeasonContentsType = "party-battle-occupation-war"
	DefaultRatingScoreGroupSeasonContentsType_SOLO_DUNGEON_1_BEST_RECORD DefaultRatingScoreGroupSeasonContentsType = "solo-dungeon-1-best-record"
	DefaultRatingScoreGroupSeasonContentsType_INFINITE_TOWER_BEST_RECORD DefaultRatingScoreGroupSeasonContentsType = "infinite-tower-best-record"
	DefaultRatingScoreGroupSeasonContentsType_PARTY_BATTLE_CAPTURE_THE_FLAG DefaultRatingScoreGroupSeasonContentsType = "party-battle-capture-the-flag"
	DefaultRatingScoreGroupSeasonContentsType_GUILD_COMBAT DefaultRatingScoreGroupSeasonContentsType = "guild-combat"
	DefaultRatingScoreGroupSeasonContentsType_SOLO_DUNGEON_2_BEST_RECORD DefaultRatingScoreGroupSeasonContentsType = "solo-dungeon-2-best-record"
	DefaultRatingScoreGroupSeasonContentsType_INGAME_CHAMPIONSHIP_DUEL_DEATH_MATCH_1VS1 DefaultRatingScoreGroupSeasonContentsType = "ingame-championship-duel-death-match-1vs1"
	DefaultRatingScoreGroupSeasonContentsType_INGAME_CHAMPIONSHIP_DUEL_TAG_MATCH_3VS3 DefaultRatingScoreGroupSeasonContentsType = "ingame-championship-duel-tag-match-3vs3"
	DefaultRatingScoreGroupSeasonContentsType_PARTY_BATTLE_LEAD_THE_BALL DefaultRatingScoreGroupSeasonContentsType = "party-battle-lead-the-ball"
	DefaultRatingScoreGroupSeasonContentsType_CHALLENGE_PARTY_BEST_RECORD DefaultRatingScoreGroupSeasonContentsType = "challenge-party-best-record"
	DefaultRatingScoreGroupSeasonContentsType_BATTLE_ROYAL_FREE_FOR_ALL DefaultRatingScoreGroupSeasonContentsType = "battle-royal-free-for-all"
	DefaultRatingScoreGroupSeasonContentsType_BATTLE_ROYAL_FREE_FOR_ALL_PARTY DefaultRatingScoreGroupSeasonContentsType = "battle-royal-free-for-all-party"
	DefaultRatingScoreGroupSeasonContentsType_MASTERY_EXP_BEST_RECORD DefaultRatingScoreGroupSeasonContentsType = "mastery-exp-best-record"
	DefaultRatingScoreGroupSeasonContentsType_SEALED_DUNGEON_TOTAL DefaultRatingScoreGroupSeasonContentsType = "sealed-dungeon-total"
	DefaultRatingScoreGroupSeasonContentsType_SEALED_DUNGEON_1 DefaultRatingScoreGroupSeasonContentsType = "sealed-dungeon-1"
	DefaultRatingScoreGroupSeasonContentsType_SEALED_DUNGEON_2 DefaultRatingScoreGroupSeasonContentsType = "sealed-dungeon-2"
	DefaultRatingScoreGroupSeasonContentsType_SEALED_DUNGEON_3 DefaultRatingScoreGroupSeasonContentsType = "sealed-dungeon-3"
	DefaultRatingScoreGroupSeasonContentsType_SEALED_DUNGEON_4 DefaultRatingScoreGroupSeasonContentsType = "sealed-dungeon-4"
	DefaultRatingScoreGroupSeasonContentsType_SEALED_DUNGEON_5 DefaultRatingScoreGroupSeasonContentsType = "sealed-dungeon-5"
	DefaultRatingScoreGroupSeasonContentsType_SEALED_DUNGEON_6 DefaultRatingScoreGroupSeasonContentsType = "sealed-dungeon-6"
	DefaultRatingScoreGroupSeasonContentsType_WAVE_DUNGEON_1 DefaultRatingScoreGroupSeasonContentsType = "wave-dungeon-1"
	DefaultRatingScoreGroupSeasonContentsType_WAVE_DUNGEON_2 DefaultRatingScoreGroupSeasonContentsType = "wave-dungeon-2"
	DefaultRatingScoreGroupSeasonContentsType_SOLO_DUNGEON_3_BEST_RECORD DefaultRatingScoreGroupSeasonContentsType = "solo-dungeon-3-best-record"
	DefaultRatingScoreGroupSeasonContentsType_SOLO_DUNGEON_4_BEST_RECORD DefaultRatingScoreGroupSeasonContentsType = "solo-dungeon-4-best-record"
	DefaultRatingScoreGroupSeasonContentsType_SOLO_DUNGEON_5_BEST_RECORD DefaultRatingScoreGroupSeasonContentsType = "solo-dungeon-5-best-record"
	DefaultRatingScoreGroupSeasonContentsType_TIER_TOTAL DefaultRatingScoreGroupSeasonContentsType = "tier-total"
	DefaultRatingScoreGroupSeasonContentsType_HYPER_RACING_GAME DefaultRatingScoreGroupSeasonContentsType = "hyper-racing-game"
	DefaultRatingScoreGroupSeasonContentsType_DUEL_NPC_CHALLENGE DefaultRatingScoreGroupSeasonContentsType = "duel-npc-challenge"
)

func (t *DefaultRatingScoreGroupSeasonContentsType) UnmarshalText(text []byte) error {
	*t = DefaultRatingScoreGroupSeasonContentsType(string(text))
	return nil
}

