package game

import (
	"bnszs-data/models"
)

// AccountLevel 模型
type AccountLevel struct {
	models.Record
	Name                            string `bns:"name;max:0" json:"name" xml:"name,attr"`
	Level                           int16 `bns:"level;key:true;required:true;min:1;max:32767" json:"level" xml:"level,attr"`
	Exp                             int64 `bns:"exp;required:true;max:9223372036854775807" json:"exp" xml:"exp,attr"`
	Ability                         AccountLevelAbility `bns:"ability;repeat:8;max:0;default:none" json:"ability" xml:"ability,attr"`
	AbilityValue                    []int32 `bns:"ability-value;repeat:8;max:1000000;default:0" json:"ability-value" xml:"ability-value,attr"`
	AbilityBaseValue                []int32 `bns:"ability-base-value;repeat:8;max:1000000;default:0" json:"ability-base-value" xml:"ability-base-value,attr"`
	BadgeSlotQuotaCategory1Premium  int8 `bns:"badge-slot-quota-category1-premium;max:1;default:0" json:"badge-slot-quota-category1-premium" xml:"badge-slot-quota-category1-premium,attr"`
	BadgeSlotQuotaCategory1Normal   int8 `bns:"badge-slot-quota-category1-normal;max:10;default:0" json:"badge-slot-quota-category1-normal" xml:"badge-slot-quota-category1-normal,attr"`
	BadgeSlotQuotaCategory2Premium  int8 `bns:"badge-slot-quota-category2-premium;max:1;default:0" json:"badge-slot-quota-category2-premium" xml:"badge-slot-quota-category2-premium,attr"`
	BadgeSlotQuotaCategory2Normal   int8 `bns:"badge-slot-quota-category2-normal;max:10;default:0" json:"badge-slot-quota-category2-normal" xml:"badge-slot-quota-category2-normal,attr"`
	BadgeSlotQuotaCategory3Premium  int8 `bns:"badge-slot-quota-category3-premium;max:1;default:0" json:"badge-slot-quota-category3-premium" xml:"badge-slot-quota-category3-premium,attr"`
	BadgeSlotQuotaCategory3Normal   int8 `bns:"badge-slot-quota-category3-normal;max:10;default:0" json:"badge-slot-quota-category3-normal" xml:"badge-slot-quota-category3-normal,attr"`
	BadgePage                       int8 `bns:"badge-page;max:3;default:0" json:"badge-page" xml:"badge-page,attr"`
	BadgeInventorySize              int8 `bns:"badge-inventory-size;max:48;default:0" json:"badge-inventory-size" xml:"badge-inventory-size,attr"`
}

// 指定表名
func (AccountLevel) TableName() string {
	return "AccountLevelData.xml"
}

// 指定版本
func (AccountLevel) TableVersion() string {
	return "2.0"
}


// AccountLevelAbility 枚举类型定义
type AccountLevelAbility string

const (
	AccountLevelAbility_NONE AccountLevelAbility = "none"
	AccountLevelAbility_ATTACK_POWER_CREATURE_MIN_MAX AccountLevelAbility = "attack-power-creature-min-max"
	AccountLevelAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MIN_MAX AccountLevelAbility = "pve-boss-level-npc-attack-power-creature-min-max"
	AccountLevelAbility_PVP_ATTACK_POWER_CREATURE_MIN_MAX AccountLevelAbility = "pvp-attack-power-creature-min-max"
	AccountLevelAbility_ATTACK_HIT_VALUE AccountLevelAbility = "attack-hit-value"
	AccountLevelAbility_ATTACK_CRITICAL_VALUE AccountLevelAbility = "attack-critical-value"
	AccountLevelAbility_ATTACK_CRITICAL_DAMAGE_VALUE AccountLevelAbility = "attack-critical-damage-value"
	AccountLevelAbility_ATTACK_ATTRIBUTE_VALUE AccountLevelAbility = "attack-attribute-value"
	AccountLevelAbility_ATTACK_PIERCE_VALUE AccountLevelAbility = "attack-pierce-value"
	AccountLevelAbility_ABNORMAL_ATTACK_POWER_VALUE AccountLevelAbility = "abnormal-attack-power-value"
	AccountLevelAbility_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "race-type-1-attack-damage-modify-percent"
	AccountLevelAbility_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "race-type-2-attack-damage-modify-percent"
	AccountLevelAbility_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "race-type-3-attack-damage-modify-percent"
	AccountLevelAbility_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "race-type-4-attack-damage-modify-percent"
	AccountLevelAbility_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "race-type-5-attack-damage-modify-percent"
	AccountLevelAbility_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "race-type-6-attack-damage-modify-percent"
	AccountLevelAbility_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "race-type-7-attack-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-1-attack-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-2-attack-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-3-attack-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-4-attack-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-5-attack-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-6-attack-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-7-attack-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-8-attack-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-9-attack-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-10-attack-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-11-attack-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-12-attack-damage-modify-percent"
	AccountLevelAbility_MAX_HP AccountLevelAbility = "max-hp"
	AccountLevelAbility_DEFEND_POWER_CREATURE_VALUE AccountLevelAbility = "defend-power-creature-value"
	AccountLevelAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_CREATURE_VALUE AccountLevelAbility = "pve-boss-level-npc-defend-power-creature-value"
	AccountLevelAbility_PVP_DEFEND_POWER_CREATURE_VALUE AccountLevelAbility = "pvp-defend-power-creature-value"
	AccountLevelAbility_DEFEND_DODGE_VALUE AccountLevelAbility = "defend-dodge-value"
	AccountLevelAbility_DEFEND_PARRY_VALUE AccountLevelAbility = "defend-parry-value"
	AccountLevelAbility_DEFEND_CRITICAL_VALUE AccountLevelAbility = "defend-critical-value"
	AccountLevelAbility_HP_REGEN AccountLevelAbility = "hp-regen"
	AccountLevelAbility_HEAL_POWER_VALUE AccountLevelAbility = "heal-power-value"
	AccountLevelAbility_ABNORMAL_DEFEND_POWER_VALUE AccountLevelAbility = "abnormal-defend-power-value"
	AccountLevelAbility_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "race-type-1-defend-damage-modify-percent"
	AccountLevelAbility_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "race-type-2-defend-damage-modify-percent"
	AccountLevelAbility_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "race-type-3-defend-damage-modify-percent"
	AccountLevelAbility_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "race-type-4-defend-damage-modify-percent"
	AccountLevelAbility_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "race-type-5-defend-damage-modify-percent"
	AccountLevelAbility_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "race-type-6-defend-damage-modify-percent"
	AccountLevelAbility_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "race-type-7-defend-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-1-defend-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-2-defend-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-3-defend-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-4-defend-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-5-defend-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-6-defend-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-7-defend-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-8-defend-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-9-defend-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-10-defend-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-11-defend-damage-modify-percent"
	AccountLevelAbility_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attribute-type-12-defend-damage-modify-percent"
	AccountLevelAbility_R_ATTACK_STIFF_DURATION_VALUE AccountLevelAbility = "r-attack-stiff-duration-value"
	AccountLevelAbility_R_DEFEND_STIFF_DURATION_VALUE AccountLevelAbility = "r-defend-stiff-duration-value"
	AccountLevelAbility_R_ATTACK_CONCENTRATE_VALUE AccountLevelAbility = "r-attack-concentrate-value"
	AccountLevelAbility_R_AOE_DEFEND_POWER_VALUE AccountLevelAbility = "r-aoe-defend-power-value"
	AccountLevelAbility_R_DEFEND_STRENGTH_CREATURE_VALUE AccountLevelAbility = "r-defend-strength-creature-value"
	AccountLevelAbility_R_ATTACK_PRECISE_CREATURE_VALUE AccountLevelAbility = "r-attack-precise-creature-value"
	AccountLevelAbility_R_ATTACK_AOE_PIERCE_VALUE AccountLevelAbility = "r-attack-aoe-pierce-value"
	AccountLevelAbility_R_ATTACK_ABNORMAL_HIT_VALUE AccountLevelAbility = "r-attack-abnormal-hit-value"
	AccountLevelAbility_R_DEFEND_ABNORMAL_DODGE_VALUE AccountLevelAbility = "r-defend-abnormal-dodge-value"
	AccountLevelAbility_R_SUPPORT_POWER_VALUE AccountLevelAbility = "r-support-power-value"
	AccountLevelAbility_DEFEND_CRITICAL_DAMAGE_VALUE AccountLevelAbility = "defend-critical-damage-value"
	AccountLevelAbility_ATTACK_ATTRIBUTE_BASE_PERCENT AccountLevelAbility = "attack-attribute-base-percent"
	AccountLevelAbility_ATTACK_CRITICAL_DAMAGE_PERCENT AccountLevelAbility = "attack-critical-damage-percent"
	AccountLevelAbility_ATTACK_DAMAGE_MODIFY_PERCENT AccountLevelAbility = "attack-damage-modify-percent"
	AccountLevelAbility_ATTACK_CRITICAL_BASE_PERCENT AccountLevelAbility = "attack-critical-base-percent"
	AccountLevelAbility_ATTACK_ABNORMAL_HIT_VALUE AccountLevelAbility = "attack-abnormal-hit-value"
	AccountLevelAbility_DEFEND_ABNORMAL_RESISTANCE_VALUE AccountLevelAbility = "defend-abnormal-resistance-value"
)

func (t *AccountLevelAbility) UnmarshalText(text []byte) error {
	*t = AccountLevelAbility(string(text))
	return nil
}

