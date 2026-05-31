package game

import (
	"bnszs-data/models"
)

// Levelupreward 模型
type Levelupreward struct {
	models.Record
	Id               int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias            string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher        LeveluprewardPublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	Level            int32 `bns:"level;required:true;min:1;max:100" json:"level" xml:"level,attr"`
	RewardItem       []string `bns:"reward-item;repeat:5;max:0" json:"reward-item" xml:"reward-item,attr"`
	RewardItemCount  []int8 `bns:"reward-item-count;repeat:5;min:-128;max:127;default:1" json:"reward-item-count" xml:"reward-item-count,attr"`
	Ability          LeveluprewardAbility `bns:"ability;repeat:5;max:0;default:none" json:"ability" xml:"ability,attr"`
	AbilityValue     []int32 `bns:"ability-value;repeat:5;max:1000000;default:0" json:"ability-value" xml:"ability-value,attr"`
}

// 指定表名
func (Levelupreward) TableName() string {
	return "LeveluprewardData.xml"
}

// 指定版本
func (Levelupreward) TableVersion() string {
	return "2.0"
}


// LeveluprewardPublisher 枚举类型定义
type LeveluprewardPublisher string

const (
	LeveluprewardPublisher_NONE LeveluprewardPublisher = "NONE"
	LeveluprewardPublisher_NCK LeveluprewardPublisher = "NCK"
	LeveluprewardPublisher_NCA LeveluprewardPublisher = "NCA"
	LeveluprewardPublisher_NCJ LeveluprewardPublisher = "NCJ"
	LeveluprewardPublisher_NCT LeveluprewardPublisher = "NCT"
	LeveluprewardPublisher_INV LeveluprewardPublisher = "INV"
	LeveluprewardPublisher_TX LeveluprewardPublisher = "TX"
	LeveluprewardPublisher_NCK_NEO_GOLD LeveluprewardPublisher = "NCK_NEO_GOLD"
)

func (t *LeveluprewardPublisher) UnmarshalText(text []byte) error {
	*t = LeveluprewardPublisher(string(text))
	return nil
}


// LeveluprewardAbility 枚举类型定义
type LeveluprewardAbility string

const (
	LeveluprewardAbility_NONE LeveluprewardAbility = "none"
	LeveluprewardAbility_ATTACK_POWER_CREATURE_MIN_MAX LeveluprewardAbility = "attack-power-creature-min-max"
	LeveluprewardAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MIN_MAX LeveluprewardAbility = "pve-boss-level-npc-attack-power-creature-min-max"
	LeveluprewardAbility_PVP_ATTACK_POWER_CREATURE_MIN_MAX LeveluprewardAbility = "pvp-attack-power-creature-min-max"
	LeveluprewardAbility_ATTACK_HIT_VALUE LeveluprewardAbility = "attack-hit-value"
	LeveluprewardAbility_ATTACK_CRITICAL_VALUE LeveluprewardAbility = "attack-critical-value"
	LeveluprewardAbility_ATTACK_CRITICAL_DAMAGE_VALUE LeveluprewardAbility = "attack-critical-damage-value"
	LeveluprewardAbility_ATTACK_ATTRIBUTE_VALUE LeveluprewardAbility = "attack-attribute-value"
	LeveluprewardAbility_ATTACK_PIERCE_VALUE LeveluprewardAbility = "attack-pierce-value"
	LeveluprewardAbility_ABNORMAL_ATTACK_POWER_VALUE LeveluprewardAbility = "abnormal-attack-power-value"
	LeveluprewardAbility_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "race-type-1-attack-damage-modify-percent"
	LeveluprewardAbility_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "race-type-2-attack-damage-modify-percent"
	LeveluprewardAbility_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "race-type-3-attack-damage-modify-percent"
	LeveluprewardAbility_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "race-type-4-attack-damage-modify-percent"
	LeveluprewardAbility_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "race-type-5-attack-damage-modify-percent"
	LeveluprewardAbility_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "race-type-6-attack-damage-modify-percent"
	LeveluprewardAbility_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "race-type-7-attack-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-1-attack-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-2-attack-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-3-attack-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-4-attack-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-5-attack-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-6-attack-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-7-attack-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-8-attack-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-9-attack-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-10-attack-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-11-attack-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-12-attack-damage-modify-percent"
	LeveluprewardAbility_MAX_HP LeveluprewardAbility = "max-hp"
	LeveluprewardAbility_DEFEND_POWER_CREATURE_VALUE LeveluprewardAbility = "defend-power-creature-value"
	LeveluprewardAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_CREATURE_VALUE LeveluprewardAbility = "pve-boss-level-npc-defend-power-creature-value"
	LeveluprewardAbility_PVP_DEFEND_POWER_CREATURE_VALUE LeveluprewardAbility = "pvp-defend-power-creature-value"
	LeveluprewardAbility_DEFEND_DODGE_VALUE LeveluprewardAbility = "defend-dodge-value"
	LeveluprewardAbility_DEFEND_PARRY_VALUE LeveluprewardAbility = "defend-parry-value"
	LeveluprewardAbility_DEFEND_CRITICAL_VALUE LeveluprewardAbility = "defend-critical-value"
	LeveluprewardAbility_HP_REGEN LeveluprewardAbility = "hp-regen"
	LeveluprewardAbility_HEAL_POWER_VALUE LeveluprewardAbility = "heal-power-value"
	LeveluprewardAbility_ABNORMAL_DEFEND_POWER_VALUE LeveluprewardAbility = "abnormal-defend-power-value"
	LeveluprewardAbility_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "race-type-1-defend-damage-modify-percent"
	LeveluprewardAbility_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "race-type-2-defend-damage-modify-percent"
	LeveluprewardAbility_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "race-type-3-defend-damage-modify-percent"
	LeveluprewardAbility_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "race-type-4-defend-damage-modify-percent"
	LeveluprewardAbility_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "race-type-5-defend-damage-modify-percent"
	LeveluprewardAbility_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "race-type-6-defend-damage-modify-percent"
	LeveluprewardAbility_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "race-type-7-defend-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-1-defend-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-2-defend-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-3-defend-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-4-defend-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-5-defend-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-6-defend-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-7-defend-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-8-defend-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-9-defend-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-10-defend-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-11-defend-damage-modify-percent"
	LeveluprewardAbility_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attribute-type-12-defend-damage-modify-percent"
	LeveluprewardAbility_R_ATTACK_STIFF_DURATION_VALUE LeveluprewardAbility = "r-attack-stiff-duration-value"
	LeveluprewardAbility_R_DEFEND_STIFF_DURATION_VALUE LeveluprewardAbility = "r-defend-stiff-duration-value"
	LeveluprewardAbility_R_ATTACK_CONCENTRATE_VALUE LeveluprewardAbility = "r-attack-concentrate-value"
	LeveluprewardAbility_R_AOE_DEFEND_POWER_VALUE LeveluprewardAbility = "r-aoe-defend-power-value"
	LeveluprewardAbility_R_DEFEND_STRENGTH_CREATURE_VALUE LeveluprewardAbility = "r-defend-strength-creature-value"
	LeveluprewardAbility_R_ATTACK_PRECISE_CREATURE_VALUE LeveluprewardAbility = "r-attack-precise-creature-value"
	LeveluprewardAbility_R_ATTACK_AOE_PIERCE_VALUE LeveluprewardAbility = "r-attack-aoe-pierce-value"
	LeveluprewardAbility_R_ATTACK_ABNORMAL_HIT_VALUE LeveluprewardAbility = "r-attack-abnormal-hit-value"
	LeveluprewardAbility_R_DEFEND_ABNORMAL_DODGE_VALUE LeveluprewardAbility = "r-defend-abnormal-dodge-value"
	LeveluprewardAbility_R_SUPPORT_POWER_VALUE LeveluprewardAbility = "r-support-power-value"
	LeveluprewardAbility_DEFEND_CRITICAL_DAMAGE_VALUE LeveluprewardAbility = "defend-critical-damage-value"
	LeveluprewardAbility_ATTACK_ATTRIBUTE_BASE_PERCENT LeveluprewardAbility = "attack-attribute-base-percent"
	LeveluprewardAbility_ATTACK_CRITICAL_DAMAGE_PERCENT LeveluprewardAbility = "attack-critical-damage-percent"
	LeveluprewardAbility_ATTACK_DAMAGE_MODIFY_PERCENT LeveluprewardAbility = "attack-damage-modify-percent"
	LeveluprewardAbility_ATTACK_CRITICAL_BASE_PERCENT LeveluprewardAbility = "attack-critical-base-percent"
	LeveluprewardAbility_ATTACK_ABNORMAL_HIT_VALUE LeveluprewardAbility = "attack-abnormal-hit-value"
	LeveluprewardAbility_DEFEND_ABNORMAL_RESISTANCE_VALUE LeveluprewardAbility = "defend-abnormal-resistance-value"
)

func (t *LeveluprewardAbility) UnmarshalText(text []byte) error {
	*t = LeveluprewardAbility(string(text))
	return nil
}

