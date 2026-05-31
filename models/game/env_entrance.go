package game

import (
	"bnszs-data/models"
)

// EnvEntrance 模型
type EnvEntrance struct {
	models.Record
	Id                   int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name                 string `bns:"name;max:0" json:"name" xml:"name,attr"`
	Desc                 string `bns:"desc;max:0" json:"desc" xml:"desc,attr"`
	Title                string `bns:"title;max:100" json:"title" xml:"title,attr"`
	TitleIcon            string `bns:"title-icon;max:256" json:"title-icon" xml:"title-icon,attr"`
	BackgroundImage      string `bns:"background-image;max:256" json:"background-image" xml:"background-image,attr"`
	AttractionBtnName    []string `bns:"attraction-btn-name;repeat:3;max:0" json:"attraction-btn-name" xml:"attraction-btn-name,attr"`
	AttractionBtnDesc    []string `bns:"attraction-btn-desc;repeat:3;max:0" json:"attraction-btn-desc" xml:"attraction-btn-desc,attr"`
	AttractionBtnImage   []string `bns:"attraction-btn-image;repeat:3;max:256" json:"attraction-btn-image" xml:"attraction-btn-image,attr"`
	AttractionNameDesc   []string `bns:"attraction-name-desc;repeat:3;max:0" json:"attraction-name-desc" xml:"attraction-name-desc,attr"`
	SeasonContentsType   EnvEntranceSeasonContentsType `bns:"season-contents-type;max:0;default:invalid" json:"season-contents-type" xml:"season-contents-type,attr"`
	AttractionShortcut   []string `bns:"attraction-shortcut;repeat:3;max:0" json:"attraction-shortcut" xml:"attraction-shortcut,attr"`
	RankingContentsType  EnvEntranceRankingContentsType `bns:"ranking-contents-type;max:0;default:invalid" json:"ranking-contents-type" xml:"ranking-contents-type,attr"`
}

// 指定表名
func (EnvEntrance) TableName() string {
	return "EnvEntranceData.xml"
}

// 指定版本
func (EnvEntrance) TableVersion() string {
	return "1.0"
}


// EnvEntranceSeasonContentsType 枚举类型定义
type EnvEntranceSeasonContentsType string

const (
	EnvEntranceSeasonContentsType_INVALID EnvEntranceSeasonContentsType = "invalid"
	EnvEntranceSeasonContentsType_DUEL_DEATH_MATCH_1VS1 EnvEntranceSeasonContentsType = "duel-death-match-1vs1"
	EnvEntranceSeasonContentsType_DUEL_DEATH_MATCH_3VS3 EnvEntranceSeasonContentsType = "duel-death-match-3vs3"
	EnvEntranceSeasonContentsType_DUEL_TAG_MATCH_3VS3 EnvEntranceSeasonContentsType = "duel-tag-match-3vs3"
	EnvEntranceSeasonContentsType_PARTY_BATTLE_OCCUPATION_WAR EnvEntranceSeasonContentsType = "party-battle-occupation-war"
	EnvEntranceSeasonContentsType_SOLO_DUNGEON_1_BEST_RECORD EnvEntranceSeasonContentsType = "solo-dungeon-1-best-record"
	EnvEntranceSeasonContentsType_INFINITE_TOWER_BEST_RECORD EnvEntranceSeasonContentsType = "infinite-tower-best-record"
	EnvEntranceSeasonContentsType_PARTY_BATTLE_CAPTURE_THE_FLAG EnvEntranceSeasonContentsType = "party-battle-capture-the-flag"
	EnvEntranceSeasonContentsType_GUILD_COMBAT EnvEntranceSeasonContentsType = "guild-combat"
	EnvEntranceSeasonContentsType_SOLO_DUNGEON_2_BEST_RECORD EnvEntranceSeasonContentsType = "solo-dungeon-2-best-record"
	EnvEntranceSeasonContentsType_INGAME_CHAMPIONSHIP_DUEL_DEATH_MATCH_1VS1 EnvEntranceSeasonContentsType = "ingame-championship-duel-death-match-1vs1"
	EnvEntranceSeasonContentsType_INGAME_CHAMPIONSHIP_DUEL_TAG_MATCH_3VS3 EnvEntranceSeasonContentsType = "ingame-championship-duel-tag-match-3vs3"
	EnvEntranceSeasonContentsType_PARTY_BATTLE_LEAD_THE_BALL EnvEntranceSeasonContentsType = "party-battle-lead-the-ball"
	EnvEntranceSeasonContentsType_CHALLENGE_PARTY_BEST_RECORD EnvEntranceSeasonContentsType = "challenge-party-best-record"
	EnvEntranceSeasonContentsType_BATTLE_ROYAL_FREE_FOR_ALL EnvEntranceSeasonContentsType = "battle-royal-free-for-all"
	EnvEntranceSeasonContentsType_BATTLE_ROYAL_FREE_FOR_ALL_PARTY EnvEntranceSeasonContentsType = "battle-royal-free-for-all-party"
	EnvEntranceSeasonContentsType_MASTERY_EXP_BEST_RECORD EnvEntranceSeasonContentsType = "mastery-exp-best-record"
)

func (t *EnvEntranceSeasonContentsType) UnmarshalText(text []byte) error {
	*t = EnvEntranceSeasonContentsType(string(text))
	return nil
}


// EnvEntranceRankingContentsType 枚举类型定义
type EnvEntranceRankingContentsType string

const (
	EnvEntranceRankingContentsType_INVALID EnvEntranceRankingContentsType = "invalid"
	EnvEntranceRankingContentsType_DUEL_DEATH_MATCH_1VS1 EnvEntranceRankingContentsType = "duel-death-match-1vs1"
	EnvEntranceRankingContentsType_DUEL_DEATH_MATCH_3VS3 EnvEntranceRankingContentsType = "duel-death-match-3vs3"
	EnvEntranceRankingContentsType_DUEL_TAG_MATCH_3VS3 EnvEntranceRankingContentsType = "duel-tag-match-3vs3"
	EnvEntranceRankingContentsType_PARTY_BATTLE_OCCUPATION_WAR EnvEntranceRankingContentsType = "party-battle-occupation-war"
	EnvEntranceRankingContentsType_SOLO_DUNGEON_1_BEST_RECORD EnvEntranceRankingContentsType = "solo-dungeon-1-best-record"
	EnvEntranceRankingContentsType_INFINITE_TOWER_BEST_RECORD EnvEntranceRankingContentsType = "infinite-tower-best-record"
	EnvEntranceRankingContentsType_PARTY_BATTLE_CAPTURE_THE_FLAG EnvEntranceRankingContentsType = "party-battle-capture-the-flag"
	EnvEntranceRankingContentsType_GUILD_COMBAT EnvEntranceRankingContentsType = "guild-combat"
	EnvEntranceRankingContentsType_SOLO_DUNGEON_2_BEST_RECORD EnvEntranceRankingContentsType = "solo-dungeon-2-best-record"
	EnvEntranceRankingContentsType_INGAME_CHAMPIONSHIP_DUEL_DEATH_MATCH_1VS1 EnvEntranceRankingContentsType = "ingame-championship-duel-death-match-1vs1"
	EnvEntranceRankingContentsType_INGAME_CHAMPIONSHIP_DUEL_TAG_MATCH_3VS3 EnvEntranceRankingContentsType = "ingame-championship-duel-tag-match-3vs3"
	EnvEntranceRankingContentsType_PARTY_BATTLE_LEAD_THE_BALL EnvEntranceRankingContentsType = "party-battle-lead-the-ball"
	EnvEntranceRankingContentsType_CHALLENGE_PARTY_BEST_RECORD EnvEntranceRankingContentsType = "challenge-party-best-record"
	EnvEntranceRankingContentsType_BATTLE_ROYAL_FREE_FOR_ALL EnvEntranceRankingContentsType = "battle-royal-free-for-all"
	EnvEntranceRankingContentsType_BATTLE_ROYAL_FREE_FOR_ALL_PARTY EnvEntranceRankingContentsType = "battle-royal-free-for-all-party"
	EnvEntranceRankingContentsType_MASTERY_EXP_BEST_RECORD EnvEntranceRankingContentsType = "mastery-exp-best-record"
	EnvEntranceRankingContentsType_SEALED_DUNGEON_TOTAL EnvEntranceRankingContentsType = "sealed-dungeon-total"
	EnvEntranceRankingContentsType_SEALED_DUNGEON_1 EnvEntranceRankingContentsType = "sealed-dungeon-1"
	EnvEntranceRankingContentsType_SEALED_DUNGEON_2 EnvEntranceRankingContentsType = "sealed-dungeon-2"
	EnvEntranceRankingContentsType_SEALED_DUNGEON_3 EnvEntranceRankingContentsType = "sealed-dungeon-3"
	EnvEntranceRankingContentsType_SEALED_DUNGEON_4 EnvEntranceRankingContentsType = "sealed-dungeon-4"
	EnvEntranceRankingContentsType_SEALED_DUNGEON_5 EnvEntranceRankingContentsType = "sealed-dungeon-5"
	EnvEntranceRankingContentsType_SEALED_DUNGEON_6 EnvEntranceRankingContentsType = "sealed-dungeon-6"
	EnvEntranceRankingContentsType_WAVE_DUNGEON_1 EnvEntranceRankingContentsType = "wave-dungeon-1"
	EnvEntranceRankingContentsType_WAVE_DUNGEON_2 EnvEntranceRankingContentsType = "wave-dungeon-2"
	EnvEntranceRankingContentsType_SOLO_DUNGEON_3_BEST_RECORD EnvEntranceRankingContentsType = "solo-dungeon-3-best-record"
	EnvEntranceRankingContentsType_SOLO_DUNGEON_4_BEST_RECORD EnvEntranceRankingContentsType = "solo-dungeon-4-best-record"
	EnvEntranceRankingContentsType_SOLO_DUNGEON_5_BEST_RECORD EnvEntranceRankingContentsType = "solo-dungeon-5-best-record"
	EnvEntranceRankingContentsType_TIER_TOTAL EnvEntranceRankingContentsType = "tier-total"
	EnvEntranceRankingContentsType_HYPER_RACING_GAME EnvEntranceRankingContentsType = "hyper-racing-game"
	EnvEntranceRankingContentsType_DUEL_NPC_CHALLENGE EnvEntranceRankingContentsType = "duel-npc-challenge"
)

func (t *EnvEntranceRankingContentsType) UnmarshalText(text []byte) error {
	*t = EnvEntranceRankingContentsType(string(text))
	return nil
}

