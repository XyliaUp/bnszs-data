package game

import (
	"bnszs-data/models"
)

// BenefitAbilitySet 模型
type BenefitAbilitySet struct {
	models.Record
	Id                int16 `bns:"id;key:true;required:true;min:1;max:1000" json:"id" xml:"id,attr"`
	Ability           BenefitAbilitySetAbility `bns:"ability;repeat:4;max:0;default:none" json:"ability" xml:"ability,attr"`
	AbilityValue      []int32 `bns:"ability-value;repeat:4;max:1000000;default:0" json:"ability-value" xml:"ability-value,attr"`
	AbilityBaseValue  []int32 `bns:"ability-base-value;repeat:4;max:1000000;default:0" json:"ability-base-value" xml:"ability-base-value,attr"`
	Name2             string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
}

// 指定表名
func (BenefitAbilitySet) TableName() string {
	return "BenefitAbilitySetData.xml"
}

// 指定版本
func (BenefitAbilitySet) TableVersion() string {
	return "1.0"
}


// BenefitAbilitySetAbility 枚举类型定义
type BenefitAbilitySetAbility string

const (
	BenefitAbilitySetAbility_NONE BenefitAbilitySetAbility = "none"
	BenefitAbilitySetAbility_ATTACK_POWER_CREATURE_MIN_MAX BenefitAbilitySetAbility = "attack-power-creature-min-max"
	BenefitAbilitySetAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MIN_MAX BenefitAbilitySetAbility = "pve-boss-level-npc-attack-power-creature-min-max"
	BenefitAbilitySetAbility_PVP_ATTACK_POWER_CREATURE_MIN_MAX BenefitAbilitySetAbility = "pvp-attack-power-creature-min-max"
	BenefitAbilitySetAbility_ATTACK_HIT_VALUE BenefitAbilitySetAbility = "attack-hit-value"
	BenefitAbilitySetAbility_ATTACK_CRITICAL_VALUE BenefitAbilitySetAbility = "attack-critical-value"
	BenefitAbilitySetAbility_ATTACK_CRITICAL_DAMAGE_VALUE BenefitAbilitySetAbility = "attack-critical-damage-value"
	BenefitAbilitySetAbility_ATTACK_ATTRIBUTE_VALUE BenefitAbilitySetAbility = "attack-attribute-value"
	BenefitAbilitySetAbility_ATTACK_PIERCE_VALUE BenefitAbilitySetAbility = "attack-pierce-value"
	BenefitAbilitySetAbility_ABNORMAL_ATTACK_POWER_VALUE BenefitAbilitySetAbility = "abnormal-attack-power-value"
	BenefitAbilitySetAbility_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "race-type-1-attack-damage-modify-percent"
	BenefitAbilitySetAbility_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "race-type-2-attack-damage-modify-percent"
	BenefitAbilitySetAbility_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "race-type-3-attack-damage-modify-percent"
	BenefitAbilitySetAbility_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "race-type-4-attack-damage-modify-percent"
	BenefitAbilitySetAbility_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "race-type-5-attack-damage-modify-percent"
	BenefitAbilitySetAbility_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "race-type-6-attack-damage-modify-percent"
	BenefitAbilitySetAbility_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "race-type-7-attack-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-1-attack-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-2-attack-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-3-attack-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-4-attack-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-5-attack-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-6-attack-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-7-attack-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-8-attack-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-9-attack-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-10-attack-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-11-attack-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-12-attack-damage-modify-percent"
	BenefitAbilitySetAbility_MAX_HP BenefitAbilitySetAbility = "max-hp"
	BenefitAbilitySetAbility_DEFEND_POWER_CREATURE_VALUE BenefitAbilitySetAbility = "defend-power-creature-value"
	BenefitAbilitySetAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_CREATURE_VALUE BenefitAbilitySetAbility = "pve-boss-level-npc-defend-power-creature-value"
	BenefitAbilitySetAbility_PVP_DEFEND_POWER_CREATURE_VALUE BenefitAbilitySetAbility = "pvp-defend-power-creature-value"
	BenefitAbilitySetAbility_DEFEND_DODGE_VALUE BenefitAbilitySetAbility = "defend-dodge-value"
	BenefitAbilitySetAbility_DEFEND_PARRY_VALUE BenefitAbilitySetAbility = "defend-parry-value"
	BenefitAbilitySetAbility_DEFEND_CRITICAL_VALUE BenefitAbilitySetAbility = "defend-critical-value"
	BenefitAbilitySetAbility_HP_REGEN BenefitAbilitySetAbility = "hp-regen"
	BenefitAbilitySetAbility_HEAL_POWER_VALUE BenefitAbilitySetAbility = "heal-power-value"
	BenefitAbilitySetAbility_ABNORMAL_DEFEND_POWER_VALUE BenefitAbilitySetAbility = "abnormal-defend-power-value"
	BenefitAbilitySetAbility_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "race-type-1-defend-damage-modify-percent"
	BenefitAbilitySetAbility_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "race-type-2-defend-damage-modify-percent"
	BenefitAbilitySetAbility_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "race-type-3-defend-damage-modify-percent"
	BenefitAbilitySetAbility_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "race-type-4-defend-damage-modify-percent"
	BenefitAbilitySetAbility_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "race-type-5-defend-damage-modify-percent"
	BenefitAbilitySetAbility_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "race-type-6-defend-damage-modify-percent"
	BenefitAbilitySetAbility_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "race-type-7-defend-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-1-defend-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-2-defend-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-3-defend-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-4-defend-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-5-defend-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-6-defend-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-7-defend-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-8-defend-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-9-defend-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-10-defend-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-11-defend-damage-modify-percent"
	BenefitAbilitySetAbility_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attribute-type-12-defend-damage-modify-percent"
	BenefitAbilitySetAbility_R_ATTACK_STIFF_DURATION_VALUE BenefitAbilitySetAbility = "r-attack-stiff-duration-value"
	BenefitAbilitySetAbility_R_DEFEND_STIFF_DURATION_VALUE BenefitAbilitySetAbility = "r-defend-stiff-duration-value"
	BenefitAbilitySetAbility_R_ATTACK_CONCENTRATE_VALUE BenefitAbilitySetAbility = "r-attack-concentrate-value"
	BenefitAbilitySetAbility_R_AOE_DEFEND_POWER_VALUE BenefitAbilitySetAbility = "r-aoe-defend-power-value"
	BenefitAbilitySetAbility_R_DEFEND_STRENGTH_CREATURE_VALUE BenefitAbilitySetAbility = "r-defend-strength-creature-value"
	BenefitAbilitySetAbility_R_ATTACK_PRECISE_CREATURE_VALUE BenefitAbilitySetAbility = "r-attack-precise-creature-value"
	BenefitAbilitySetAbility_R_ATTACK_AOE_PIERCE_VALUE BenefitAbilitySetAbility = "r-attack-aoe-pierce-value"
	BenefitAbilitySetAbility_R_ATTACK_ABNORMAL_HIT_VALUE BenefitAbilitySetAbility = "r-attack-abnormal-hit-value"
	BenefitAbilitySetAbility_R_DEFEND_ABNORMAL_DODGE_VALUE BenefitAbilitySetAbility = "r-defend-abnormal-dodge-value"
	BenefitAbilitySetAbility_R_SUPPORT_POWER_VALUE BenefitAbilitySetAbility = "r-support-power-value"
	BenefitAbilitySetAbility_DEFEND_CRITICAL_DAMAGE_VALUE BenefitAbilitySetAbility = "defend-critical-damage-value"
	BenefitAbilitySetAbility_ATTACK_ATTRIBUTE_BASE_PERCENT BenefitAbilitySetAbility = "attack-attribute-base-percent"
	BenefitAbilitySetAbility_ATTACK_CRITICAL_DAMAGE_PERCENT BenefitAbilitySetAbility = "attack-critical-damage-percent"
	BenefitAbilitySetAbility_ATTACK_DAMAGE_MODIFY_PERCENT BenefitAbilitySetAbility = "attack-damage-modify-percent"
	BenefitAbilitySetAbility_ATTACK_CRITICAL_BASE_PERCENT BenefitAbilitySetAbility = "attack-critical-base-percent"
	BenefitAbilitySetAbility_ATTACK_ABNORMAL_HIT_VALUE BenefitAbilitySetAbility = "attack-abnormal-hit-value"
	BenefitAbilitySetAbility_DEFEND_ABNORMAL_RESISTANCE_VALUE BenefitAbilitySetAbility = "defend-abnormal-resistance-value"
)

func (t *BenefitAbilitySetAbility) UnmarshalText(text []byte) error {
	*t = BenefitAbilitySetAbility(string(text))
	return nil
}

