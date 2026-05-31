package game

import (
	"bnszs-data/models"
)

// Collecting 模型
type Collecting struct {
	models.Record
	Id                int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name              string `bns:"name;max:0" json:"name" xml:"name,attr"`
	CollectingCloset  CollectingCloset `bns:"closet" json:"closet" xml:"closet"`
}

// 指定表名
func (Collecting) TableName() string {
	return "CollectingData.xml"
}

// 指定版本
func (Collecting) TableVersion() string {
	return "1.0"
}


// CollectingCloset 子结构
type CollectingCloset struct {
	Category                 CollectingClosetCategory `bns:"category;max:0;default:category1" json:"category" xml:"category,attr"`
	CollectCloset            []string `bns:"collect-closet;repeat:8;max:0" json:"collect-closet" xml:"collect-closet,attr"`
	CollectClosetReplace     []string `bns:"collect-closet-replace;repeat:8;max:0" json:"collect-closet-replace" xml:"collect-closet-replace,attr"`
	CollectClosetSubreplace  []string `bns:"collect-closet-subreplace;repeat:8;max:0" json:"collect-closet-subreplace" xml:"collect-closet-subreplace,attr"`
	CollectSkillSkin         []string `bns:"collect-skill-skin;repeat:4;max:0" json:"collect-skill-skin" xml:"collect-skill-skin,attr"`
	RewardItem               []string `bns:"reward-item;repeat:6;max:0" json:"reward-item" xml:"reward-item,attr"`
	RewardItemCount          []int16 `bns:"reward-item-count;repeat:6;min:-32768;max:32767;default:0" json:"reward-item-count" xml:"reward-item-count,attr"`
	RewardMoney              int32 `bns:"reward-money;min:-2147483647;default:0" json:"reward-money" xml:"reward-money,attr"`
	RewardCollectingScore    int32 `bns:"reward-collecting-score;min:-2147483647;default:0" json:"reward-collecting-score" xml:"reward-collecting-score,attr"`
	Ability                  CollectingClosetAbility `bns:"ability;repeat:3;max:0;default:none" json:"ability" xml:"ability,attr"`
	AbilityValue             []int32 `bns:"ability-value;repeat:3;max:1000000;default:0" json:"ability-value" xml:"ability-value,attr"`
	AbilityBaseValue         []int32 `bns:"ability-base-value;repeat:3;max:1000000;default:0" json:"ability-base-value" xml:"ability-base-value,attr"`
	ExpirationTime           string `bns:"expiration-time;max:0" json:"expiration-time" xml:"expiration-time,attr"`
	CanNotUsed               bool `bns:"can-not-used;max:0;default:n" json:"can-not-used" xml:"can-not-used,attr"`
}

// CollectingClosetCategory 枚举类型定义
type CollectingClosetCategory string

const (
	CollectingClosetCategory_NONE CollectingClosetCategory = "none"
	CollectingClosetCategory_CATEGORY1 CollectingClosetCategory = "category1"
	CollectingClosetCategory_CATEGORY2 CollectingClosetCategory = "category2"
	CollectingClosetCategory_CATEGORY3 CollectingClosetCategory = "category3"
	CollectingClosetCategory_CATEGORY4 CollectingClosetCategory = "category4"
	CollectingClosetCategory_CATEGORY5 CollectingClosetCategory = "category5"
	CollectingClosetCategory_CATEGORY6 CollectingClosetCategory = "category6"
	CollectingClosetCategory_CATEGORY7 CollectingClosetCategory = "category7"
	CollectingClosetCategory_CATEGORY8 CollectingClosetCategory = "category8"
	CollectingClosetCategory_CATEGORY9 CollectingClosetCategory = "category9"
	CollectingClosetCategory_CATEGORY10 CollectingClosetCategory = "category10"
	CollectingClosetCategory_CATEGORY_SPECIAL CollectingClosetCategory = "category-special"
)

func (t *CollectingClosetCategory) UnmarshalText(text []byte) error {
	*t = CollectingClosetCategory(string(text))
	return nil
}


// CollectingClosetAbility 枚举类型定义
type CollectingClosetAbility string

const (
	CollectingClosetAbility_NONE CollectingClosetAbility = "none"
	CollectingClosetAbility_ATTACK_POWER_CREATURE_MIN_MAX CollectingClosetAbility = "attack-power-creature-min-max"
	CollectingClosetAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MIN_MAX CollectingClosetAbility = "pve-boss-level-npc-attack-power-creature-min-max"
	CollectingClosetAbility_PVP_ATTACK_POWER_CREATURE_MIN_MAX CollectingClosetAbility = "pvp-attack-power-creature-min-max"
	CollectingClosetAbility_ATTACK_HIT_VALUE CollectingClosetAbility = "attack-hit-value"
	CollectingClosetAbility_ATTACK_CRITICAL_VALUE CollectingClosetAbility = "attack-critical-value"
	CollectingClosetAbility_ATTACK_CRITICAL_DAMAGE_VALUE CollectingClosetAbility = "attack-critical-damage-value"
	CollectingClosetAbility_ATTACK_ATTRIBUTE_VALUE CollectingClosetAbility = "attack-attribute-value"
	CollectingClosetAbility_ATTACK_PIERCE_VALUE CollectingClosetAbility = "attack-pierce-value"
	CollectingClosetAbility_ABNORMAL_ATTACK_POWER_VALUE CollectingClosetAbility = "abnormal-attack-power-value"
	CollectingClosetAbility_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "race-type-1-attack-damage-modify-percent"
	CollectingClosetAbility_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "race-type-2-attack-damage-modify-percent"
	CollectingClosetAbility_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "race-type-3-attack-damage-modify-percent"
	CollectingClosetAbility_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "race-type-4-attack-damage-modify-percent"
	CollectingClosetAbility_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "race-type-5-attack-damage-modify-percent"
	CollectingClosetAbility_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "race-type-6-attack-damage-modify-percent"
	CollectingClosetAbility_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "race-type-7-attack-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-1-attack-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-2-attack-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-3-attack-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-4-attack-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-5-attack-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-6-attack-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-7-attack-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-8-attack-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-9-attack-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-10-attack-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-11-attack-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-12-attack-damage-modify-percent"
	CollectingClosetAbility_MAX_HP CollectingClosetAbility = "max-hp"
	CollectingClosetAbility_DEFEND_POWER_CREATURE_VALUE CollectingClosetAbility = "defend-power-creature-value"
	CollectingClosetAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_CREATURE_VALUE CollectingClosetAbility = "pve-boss-level-npc-defend-power-creature-value"
	CollectingClosetAbility_PVP_DEFEND_POWER_CREATURE_VALUE CollectingClosetAbility = "pvp-defend-power-creature-value"
	CollectingClosetAbility_DEFEND_DODGE_VALUE CollectingClosetAbility = "defend-dodge-value"
	CollectingClosetAbility_DEFEND_PARRY_VALUE CollectingClosetAbility = "defend-parry-value"
	CollectingClosetAbility_DEFEND_CRITICAL_VALUE CollectingClosetAbility = "defend-critical-value"
	CollectingClosetAbility_HP_REGEN CollectingClosetAbility = "hp-regen"
	CollectingClosetAbility_HEAL_POWER_VALUE CollectingClosetAbility = "heal-power-value"
	CollectingClosetAbility_ABNORMAL_DEFEND_POWER_VALUE CollectingClosetAbility = "abnormal-defend-power-value"
	CollectingClosetAbility_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "race-type-1-defend-damage-modify-percent"
	CollectingClosetAbility_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "race-type-2-defend-damage-modify-percent"
	CollectingClosetAbility_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "race-type-3-defend-damage-modify-percent"
	CollectingClosetAbility_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "race-type-4-defend-damage-modify-percent"
	CollectingClosetAbility_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "race-type-5-defend-damage-modify-percent"
	CollectingClosetAbility_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "race-type-6-defend-damage-modify-percent"
	CollectingClosetAbility_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "race-type-7-defend-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-1-defend-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-2-defend-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-3-defend-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-4-defend-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-5-defend-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-6-defend-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-7-defend-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-8-defend-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-9-defend-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-10-defend-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-11-defend-damage-modify-percent"
	CollectingClosetAbility_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attribute-type-12-defend-damage-modify-percent"
	CollectingClosetAbility_R_ATTACK_STIFF_DURATION_VALUE CollectingClosetAbility = "r-attack-stiff-duration-value"
	CollectingClosetAbility_R_DEFEND_STIFF_DURATION_VALUE CollectingClosetAbility = "r-defend-stiff-duration-value"
	CollectingClosetAbility_R_ATTACK_CONCENTRATE_VALUE CollectingClosetAbility = "r-attack-concentrate-value"
	CollectingClosetAbility_R_AOE_DEFEND_POWER_VALUE CollectingClosetAbility = "r-aoe-defend-power-value"
	CollectingClosetAbility_R_DEFEND_STRENGTH_CREATURE_VALUE CollectingClosetAbility = "r-defend-strength-creature-value"
	CollectingClosetAbility_R_ATTACK_PRECISE_CREATURE_VALUE CollectingClosetAbility = "r-attack-precise-creature-value"
	CollectingClosetAbility_R_ATTACK_AOE_PIERCE_VALUE CollectingClosetAbility = "r-attack-aoe-pierce-value"
	CollectingClosetAbility_R_ATTACK_ABNORMAL_HIT_VALUE CollectingClosetAbility = "r-attack-abnormal-hit-value"
	CollectingClosetAbility_R_DEFEND_ABNORMAL_DODGE_VALUE CollectingClosetAbility = "r-defend-abnormal-dodge-value"
	CollectingClosetAbility_R_SUPPORT_POWER_VALUE CollectingClosetAbility = "r-support-power-value"
	CollectingClosetAbility_DEFEND_CRITICAL_DAMAGE_VALUE CollectingClosetAbility = "defend-critical-damage-value"
	CollectingClosetAbility_ATTACK_ATTRIBUTE_BASE_PERCENT CollectingClosetAbility = "attack-attribute-base-percent"
	CollectingClosetAbility_ATTACK_CRITICAL_DAMAGE_PERCENT CollectingClosetAbility = "attack-critical-damage-percent"
	CollectingClosetAbility_ATTACK_DAMAGE_MODIFY_PERCENT CollectingClosetAbility = "attack-damage-modify-percent"
	CollectingClosetAbility_ATTACK_CRITICAL_BASE_PERCENT CollectingClosetAbility = "attack-critical-base-percent"
	CollectingClosetAbility_ATTACK_ABNORMAL_HIT_VALUE CollectingClosetAbility = "attack-abnormal-hit-value"
	CollectingClosetAbility_DEFEND_ABNORMAL_RESISTANCE_VALUE CollectingClosetAbility = "defend-abnormal-resistance-value"
)

func (t *CollectingClosetAbility) UnmarshalText(text []byte) error {
	*t = CollectingClosetAbility(string(text))
	return nil
}

