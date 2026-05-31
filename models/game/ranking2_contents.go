package game

import (
	"bnszs-data/models"
)

// Ranking2Contents 模型
type Ranking2Contents struct {
	models.Record
	Id                 int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias              string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	ContentsType       Ranking2ContentsContentsType `bns:"contents-type;required:true;max:0" json:"contents-type" xml:"contents-type,attr"`
	PlayerType         Ranking2ContentsPlayerType `bns:"player-type;required:true;max:0" json:"player-type" xml:"player-type,attr"`
	ScoreType          Ranking2ContentsScoreType `bns:"score-type;required:true;max:0" json:"score-type" xml:"score-type,attr"`
	MinimumScore       int32 `bns:"minimum-score;min:1;default:1" json:"minimum-score" xml:"minimum-score,attr"`
	ContentsBannerImg  string `bns:"contents-banner-img;max:256" json:"contents-banner-img" xml:"contents-banner-img,attr"`
	ContentsName       string `bns:"contents-name;max:0" json:"contents-name" xml:"contents-name,attr"`
	SortNumber         int8 `bns:"sort-number;min:-128;max:127;default:1" json:"sort-number" xml:"sort-number,attr"`
}

// 指定表名
func (Ranking2Contents) TableName() string {
	return "Ranking2ContentsData.xml"
}

// 指定版本
func (Ranking2Contents) TableVersion() string {
	return "10.0"
}


// Ranking2ContentsContentsType 枚举类型定义
type Ranking2ContentsContentsType string

const (
	Ranking2ContentsContentsType_INVALID Ranking2ContentsContentsType = "invalid"
	Ranking2ContentsContentsType_DUEL_DEATH_MATCH_1VS1 Ranking2ContentsContentsType = "duel-death-match-1vs1"
	Ranking2ContentsContentsType_DUEL_DEATH_MATCH_3VS3 Ranking2ContentsContentsType = "duel-death-match-3vs3"
	Ranking2ContentsContentsType_DUEL_TAG_MATCH_3VS3 Ranking2ContentsContentsType = "duel-tag-match-3vs3"
	Ranking2ContentsContentsType_PARTY_BATTLE_OCCUPATION_WAR Ranking2ContentsContentsType = "party-battle-occupation-war"
	Ranking2ContentsContentsType_SOLO_DUNGEON_1_BEST_RECORD Ranking2ContentsContentsType = "solo-dungeon-1-best-record"
	Ranking2ContentsContentsType_INFINITE_TOWER_BEST_RECORD Ranking2ContentsContentsType = "infinite-tower-best-record"
	Ranking2ContentsContentsType_PARTY_BATTLE_CAPTURE_THE_FLAG Ranking2ContentsContentsType = "party-battle-capture-the-flag"
	Ranking2ContentsContentsType_GUILD_COMBAT Ranking2ContentsContentsType = "guild-combat"
	Ranking2ContentsContentsType_SOLO_DUNGEON_2_BEST_RECORD Ranking2ContentsContentsType = "solo-dungeon-2-best-record"
	Ranking2ContentsContentsType_INGAME_CHAMPIONSHIP_DUEL_DEATH_MATCH_1VS1 Ranking2ContentsContentsType = "ingame-championship-duel-death-match-1vs1"
	Ranking2ContentsContentsType_INGAME_CHAMPIONSHIP_DUEL_TAG_MATCH_3VS3 Ranking2ContentsContentsType = "ingame-championship-duel-tag-match-3vs3"
	Ranking2ContentsContentsType_PARTY_BATTLE_LEAD_THE_BALL Ranking2ContentsContentsType = "party-battle-lead-the-ball"
	Ranking2ContentsContentsType_CHALLENGE_PARTY_BEST_RECORD Ranking2ContentsContentsType = "challenge-party-best-record"
	Ranking2ContentsContentsType_BATTLE_ROYAL_FREE_FOR_ALL Ranking2ContentsContentsType = "battle-royal-free-for-all"
	Ranking2ContentsContentsType_BATTLE_ROYAL_FREE_FOR_ALL_PARTY Ranking2ContentsContentsType = "battle-royal-free-for-all-party"
	Ranking2ContentsContentsType_MASTERY_EXP_BEST_RECORD Ranking2ContentsContentsType = "mastery-exp-best-record"
	Ranking2ContentsContentsType_SEALED_DUNGEON_TOTAL Ranking2ContentsContentsType = "sealed-dungeon-total"
	Ranking2ContentsContentsType_SEALED_DUNGEON_1 Ranking2ContentsContentsType = "sealed-dungeon-1"
	Ranking2ContentsContentsType_SEALED_DUNGEON_2 Ranking2ContentsContentsType = "sealed-dungeon-2"
	Ranking2ContentsContentsType_SEALED_DUNGEON_3 Ranking2ContentsContentsType = "sealed-dungeon-3"
	Ranking2ContentsContentsType_SEALED_DUNGEON_4 Ranking2ContentsContentsType = "sealed-dungeon-4"
	Ranking2ContentsContentsType_SEALED_DUNGEON_5 Ranking2ContentsContentsType = "sealed-dungeon-5"
	Ranking2ContentsContentsType_SEALED_DUNGEON_6 Ranking2ContentsContentsType = "sealed-dungeon-6"
	Ranking2ContentsContentsType_WAVE_DUNGEON_1 Ranking2ContentsContentsType = "wave-dungeon-1"
	Ranking2ContentsContentsType_WAVE_DUNGEON_2 Ranking2ContentsContentsType = "wave-dungeon-2"
	Ranking2ContentsContentsType_SOLO_DUNGEON_3_BEST_RECORD Ranking2ContentsContentsType = "solo-dungeon-3-best-record"
	Ranking2ContentsContentsType_SOLO_DUNGEON_4_BEST_RECORD Ranking2ContentsContentsType = "solo-dungeon-4-best-record"
	Ranking2ContentsContentsType_SOLO_DUNGEON_5_BEST_RECORD Ranking2ContentsContentsType = "solo-dungeon-5-best-record"
	Ranking2ContentsContentsType_TIER_TOTAL Ranking2ContentsContentsType = "tier-total"
	Ranking2ContentsContentsType_HYPER_RACING_GAME Ranking2ContentsContentsType = "hyper-racing-game"
	Ranking2ContentsContentsType_DUEL_NPC_CHALLENGE Ranking2ContentsContentsType = "duel-npc-challenge"
)

func (t *Ranking2ContentsContentsType) UnmarshalText(text []byte) error {
	*t = Ranking2ContentsContentsType(string(text))
	return nil
}


// Ranking2ContentsPlayerType 枚举类型定义
type Ranking2ContentsPlayerType string

const (
	Ranking2ContentsPlayerType_INVALID Ranking2ContentsPlayerType = "invalid"
	Ranking2ContentsPlayerType_PC Ranking2ContentsPlayerType = "pc"
	Ranking2ContentsPlayerType_GUILD Ranking2ContentsPlayerType = "guild"
	Ranking2ContentsPlayerType_CHALLENGE_PARTY Ranking2ContentsPlayerType = "challenge-party"
)

func (t *Ranking2ContentsPlayerType) UnmarshalText(text []byte) error {
	*t = Ranking2ContentsPlayerType(string(text))
	return nil
}


// Ranking2ContentsScoreType 枚举类型定义
type Ranking2ContentsScoreType string

const (
	Ranking2ContentsScoreType_INVALID Ranking2ContentsScoreType = "invalid"
	Ranking2ContentsScoreType_UPDATE Ranking2ContentsScoreType = "update"
	Ranking2ContentsScoreType_BEST_UPDATE Ranking2ContentsScoreType = "best-update"
)

func (t *Ranking2ContentsScoreType) UnmarshalText(text []byte) error {
	*t = Ranking2ContentsScoreType(string(text))
	return nil
}

