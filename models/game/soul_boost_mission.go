package game

import (
	"bnszs-data/models"
)

// SoulBoostMission 模型
type SoulBoostMission struct {
	models.Record
	Id              int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias           string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	MissionType     SoulBoostMissionMissionType `bns:"mission-type;max:0;default:none" json:"mission-type" xml:"mission-type,attr"`
	EntityType      SoulBoostMissionEntityType `bns:"entity-type;repeat:10;max:0;default:none" json:"entity-type" xml:"entity-type,attr"`
	ConditionAlias  []string `bns:"condition-alias;repeat:10;max:70" json:"condition-alias" xml:"condition-alias,attr"`
	Condition       []int64 `bns:"condition;repeat:10;min:-9223372036854775807;max:9223372036854775807;default:0" json:"condition" xml:"condition,attr"`
}

// 指定表名
func (SoulBoostMission) TableName() string {
	return "SoulBoostMissionData.xml"
}

// 指定版本
func (SoulBoostMission) TableVersion() string {
	return "6.0"
}


// SoulBoostMissionMissionType 枚举类型定义
type SoulBoostMissionMissionType string

const (
	SoulBoostMissionMissionType_NONE SoulBoostMissionMissionType = "none"
	SoulBoostMissionMissionType_PC_LOGIN SoulBoostMissionMissionType = "pc-login"
	SoulBoostMissionMissionType_COMPLETE_CHALLENGE_DAILY SoulBoostMissionMissionType = "complete-challenge-daily"
	SoulBoostMissionMissionType_COMPLETE_CHALLENGE_WEEKLY SoulBoostMissionMissionType = "complete-challenge-weekly"
	SoulBoostMissionMissionType_COMPLETE_QUEST SoulBoostMissionMissionType = "complete-quest"
	SoulBoostMissionMissionType_PLAY_TIME SoulBoostMissionMissionType = "play-time"
	SoulBoostMissionMissionType_PLAY_TIME_IN_ZONE SoulBoostMissionMissionType = "play-time-in-zone"
	SoulBoostMissionMissionType_TIME_BASED_PLAY_REWARD SoulBoostMissionMissionType = "time-based-play-reward"
	SoulBoostMissionMissionType_KILL_NPC SoulBoostMissionMissionType = "kill-npc"
	SoulBoostMissionMissionType_JOIN_PARTY_BATTLE SoulBoostMissionMissionType = "join-party-battle"
	SoulBoostMissionMissionType_KILL_PC_IN_PARTY_BATTLE SoulBoostMissionMissionType = "kill-pc-in-party-battle"
	SoulBoostMissionMissionType_ACCOUNT_LEVEL SoulBoostMissionMissionType = "account-level"
	SoulBoostMissionMissionType_TRY_TRANSFORM_EQUIP_ITEM SoulBoostMissionMissionType = "try-transform-equip-item"
	SoulBoostMissionMissionType_TRANSFORM_ITEM SoulBoostMissionMissionType = "transform-item"
	SoulBoostMissionMissionType_PC_LEVEL SoulBoostMissionMissionType = "pc-level"
	SoulBoostMissionMissionType_PC_MASTERY_LEVEL SoulBoostMissionMissionType = "pc-mastery-level"
	SoulBoostMissionMissionType_EXCHANGE_ITEM_IN_ZONE SoulBoostMissionMissionType = "exchange-item-in-zone"
	SoulBoostMissionMissionType_LOOT_ITEM_IN_ZONE SoulBoostMissionMissionType = "loot-item-in-zone"
	SoulBoostMissionMissionType_PURCHASE_ITEM_FROM_NPC SoulBoostMissionMissionType = "purchase-item-from-npc"
	SoulBoostMissionMissionType_USE_ITEM SoulBoostMissionMissionType = "use-item"
	SoulBoostMissionMissionType_PROCESS_GLYPH_FUSION SoulBoostMissionMissionType = "process-glyph-fusion"
	SoulBoostMissionMissionType_EQUIP_GLYPH SoulBoostMissionMissionType = "equip-glyph"
	SoulBoostMissionMissionType_JOIN_GUILD SoulBoostMissionMissionType = "join-guild"
	SoulBoostMissionMissionType_COMPLETE_QUEST_GUILD SoulBoostMissionMissionType = "complete-quest-guild"
	SoulBoostMissionMissionType_MANIPULATE_ENV SoulBoostMissionMissionType = "manipulate-env"
	SoulBoostMissionMissionType_REPAIR_ITEM SoulBoostMissionMissionType = "repair-item"
	SoulBoostMissionMissionType_DECOMPOSE_ITEM SoulBoostMissionMissionType = "decompose-item"
	SoulBoostMissionMissionType_IMPROVE_ITEM SoulBoostMissionMissionType = "improve-item"
	SoulBoostMissionMissionType_EQUIP_ITEM SoulBoostMissionMissionType = "equip-item"
	SoulBoostMissionMissionType_SEALED_DUNGEON_CLEAR SoulBoostMissionMissionType = "sealed-dungeon-clear"
	SoulBoostMissionMissionType_IMPROVE_ITEM_SET_BONUS_TOTAL_LEVEL SoulBoostMissionMissionType = "improve-item-set-bonus-total-level"
	SoulBoostMissionMissionType_DECOMPOSE_RANDOM_BOX SoulBoostMissionMissionType = "decompose-random-box"
	SoulBoostMissionMissionType_ACQUIRE_QUEST_REWARD SoulBoostMissionMissionType = "acquire-quest-reward"
	SoulBoostMissionMissionType_ACQUIRE_QUEST_BONUS_REWARD SoulBoostMissionMissionType = "acquire-quest-bonus-reward"
	SoulBoostMissionMissionType_FEEDING_EQUIP_GEM SoulBoostMissionMissionType = "feeding-equip-gem"
	SoulBoostMissionMissionType_WORLD_ACCOUNT_COMBINATION SoulBoostMissionMissionType = "world-account-combination"
	SoulBoostMissionMissionType_WORLD_ACCOUNT_CARD_COLLECTION_EQUIP SoulBoostMissionMissionType = "world-account-card-collection-equip"
	SoulBoostMissionMissionType_ATTACH_EQUIP_GEM_PIECE SoulBoostMissionMissionType = "attach-equip-gem-piece"
)

func (t *SoulBoostMissionMissionType) UnmarshalText(text []byte) error {
	*t = SoulBoostMissionMissionType(string(text))
	return nil
}


// SoulBoostMissionEntityType 枚举类型定义
type SoulBoostMissionEntityType string

const (
	SoulBoostMissionEntityType_NONE SoulBoostMissionEntityType = "none"
	SoulBoostMissionEntityType_ZONE SoulBoostMissionEntityType = "zone"
	SoulBoostMissionEntityType_NPC SoulBoostMissionEntityType = "npc"
	SoulBoostMissionEntityType_ITEM SoulBoostMissionEntityType = "item"
	SoulBoostMissionEntityType_QUEST SoulBoostMissionEntityType = "quest"
	SoulBoostMissionEntityType_PARTY_BATTLE_FIELD_TYPE SoulBoostMissionEntityType = "party-battle-field-type"
	SoulBoostMissionEntityType_RECIPE_CATEGORY SoulBoostMissionEntityType = "recipe-category"
	SoulBoostMissionEntityType_EQUIP_TYPE SoulBoostMissionEntityType = "equip-type"
	SoulBoostMissionEntityType_ITEM_GRADE SoulBoostMissionEntityType = "item-grade"
	SoulBoostMissionEntityType_GLYPH_COLOR SoulBoostMissionEntityType = "glyph-color"
	SoulBoostMissionEntityType_GLYPH_GRADE SoulBoostMissionEntityType = "glyph-grade"
	SoulBoostMissionEntityType_GLYPH_REWARD_TYPE SoulBoostMissionEntityType = "glyph-reward-type"
	SoulBoostMissionEntityType_ENV SoulBoostMissionEntityType = "env"
	SoulBoostMissionEntityType_MARKET_CATEGORY_2 SoulBoostMissionEntityType = "market-category-2"
	SoulBoostMissionEntityType_MARKET_CATEGORY_3 SoulBoostMissionEntityType = "market-category-3"
	SoulBoostMissionEntityType_ITEM_GENERATION SoulBoostMissionEntityType = "item-generation"
	SoulBoostMissionEntityType_STAGE_NUMBER SoulBoostMissionEntityType = "stage-number"
	SoulBoostMissionEntityType_IMPROVE_LEVEL SoulBoostMissionEntityType = "improve-level"
	SoulBoostMissionEntityType_ITEM_IMPROVE_SET_BONUS SoulBoostMissionEntityType = "item-improve-set-bonus"
	SoulBoostMissionEntityType_DUNGEON SoulBoostMissionEntityType = "dungeon"
	SoulBoostMissionEntityType_SEALED_DUNGEON_LEVEL SoulBoostMissionEntityType = "sealed-dungeon-level"
	SoulBoostMissionEntityType_VALUE SoulBoostMissionEntityType = "value"
	SoulBoostMissionEntityType_WORLD_ACCOUNT_COMBINATION SoulBoostMissionEntityType = "world-account-combination"
	SoulBoostMissionEntityType_WORLD_ACCOUNT_CARD_COLLECTION SoulBoostMissionEntityType = "world-account-card-collection"
)

func (t *SoulBoostMissionEntityType) UnmarshalText(text []byte) error {
	*t = SoulBoostMissionEntityType(string(text))
	return nil
}

