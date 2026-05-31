package game

import (
	"bnszs-data/models"
)

// RelicSystem 模型
type RelicSystem struct {
	models.Record
	Alias                string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	InventorySizeX       int8 `bns:"inventory-size-x;min:1;max:9;default:1" json:"inventory-size-x" xml:"inventory-size-x,attr"`
	InventorySizeY       int8 `bns:"inventory-size-y;min:1;max:9;default:1" json:"inventory-size-y" xml:"inventory-size-y,attr"`
	Ability              RelicSystemAbility `bns:"ability;repeat:40;max:0;default:none" json:"ability" xml:"ability,attr"`
	AbilityValueMax      []int32 `bns:"ability-value-max;repeat:40;min:1;max:1000000;default:1" json:"ability-value-max" xml:"ability-value-max,attr"`
	AbilityBaseValueMax  []int32 `bns:"ability-base-value-max;repeat:40;min:1;max:1000000;default:1" json:"ability-base-value-max" xml:"ability-base-value-max,attr"`
}

// 指定表名
func (RelicSystem) TableName() string {
	return "RelicSystemData.xml"
}

// 指定版本
func (RelicSystem) TableVersion() string {
	return "2.0"
}


// RelicSystemAbility 枚举类型定义
type RelicSystemAbility string

const (
	RelicSystemAbility_NONE RelicSystemAbility = "none"
	RelicSystemAbility_ATTACK_POWER_CREATURE_MIN_MAX RelicSystemAbility = "attack-power-creature-min-max"
	RelicSystemAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MIN_MAX RelicSystemAbility = "pve-boss-level-npc-attack-power-creature-min-max"
	RelicSystemAbility_PVP_ATTACK_POWER_CREATURE_MIN_MAX RelicSystemAbility = "pvp-attack-power-creature-min-max"
	RelicSystemAbility_ATTACK_HIT_VALUE RelicSystemAbility = "attack-hit-value"
	RelicSystemAbility_ATTACK_CRITICAL_VALUE RelicSystemAbility = "attack-critical-value"
	RelicSystemAbility_ATTACK_CRITICAL_DAMAGE_VALUE RelicSystemAbility = "attack-critical-damage-value"
	RelicSystemAbility_ATTACK_ATTRIBUTE_VALUE RelicSystemAbility = "attack-attribute-value"
	RelicSystemAbility_ATTACK_PIERCE_VALUE RelicSystemAbility = "attack-pierce-value"
	RelicSystemAbility_ABNORMAL_ATTACK_POWER_VALUE RelicSystemAbility = "abnormal-attack-power-value"
	RelicSystemAbility_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "race-type-1-attack-damage-modify-percent"
	RelicSystemAbility_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "race-type-2-attack-damage-modify-percent"
	RelicSystemAbility_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "race-type-3-attack-damage-modify-percent"
	RelicSystemAbility_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "race-type-4-attack-damage-modify-percent"
	RelicSystemAbility_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "race-type-5-attack-damage-modify-percent"
	RelicSystemAbility_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "race-type-6-attack-damage-modify-percent"
	RelicSystemAbility_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "race-type-7-attack-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-1-attack-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-2-attack-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-3-attack-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-4-attack-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-5-attack-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-6-attack-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-7-attack-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-8-attack-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-9-attack-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-10-attack-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-11-attack-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-12-attack-damage-modify-percent"
	RelicSystemAbility_MAX_HP RelicSystemAbility = "max-hp"
	RelicSystemAbility_DEFEND_POWER_CREATURE_VALUE RelicSystemAbility = "defend-power-creature-value"
	RelicSystemAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_CREATURE_VALUE RelicSystemAbility = "pve-boss-level-npc-defend-power-creature-value"
	RelicSystemAbility_PVP_DEFEND_POWER_CREATURE_VALUE RelicSystemAbility = "pvp-defend-power-creature-value"
	RelicSystemAbility_DEFEND_DODGE_VALUE RelicSystemAbility = "defend-dodge-value"
	RelicSystemAbility_DEFEND_PARRY_VALUE RelicSystemAbility = "defend-parry-value"
	RelicSystemAbility_DEFEND_CRITICAL_VALUE RelicSystemAbility = "defend-critical-value"
	RelicSystemAbility_HP_REGEN RelicSystemAbility = "hp-regen"
	RelicSystemAbility_HEAL_POWER_VALUE RelicSystemAbility = "heal-power-value"
	RelicSystemAbility_ABNORMAL_DEFEND_POWER_VALUE RelicSystemAbility = "abnormal-defend-power-value"
	RelicSystemAbility_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "race-type-1-defend-damage-modify-percent"
	RelicSystemAbility_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "race-type-2-defend-damage-modify-percent"
	RelicSystemAbility_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "race-type-3-defend-damage-modify-percent"
	RelicSystemAbility_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "race-type-4-defend-damage-modify-percent"
	RelicSystemAbility_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "race-type-5-defend-damage-modify-percent"
	RelicSystemAbility_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "race-type-6-defend-damage-modify-percent"
	RelicSystemAbility_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "race-type-7-defend-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-1-defend-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-2-defend-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-3-defend-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-4-defend-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-5-defend-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-6-defend-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-7-defend-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-8-defend-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-9-defend-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-10-defend-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-11-defend-damage-modify-percent"
	RelicSystemAbility_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attribute-type-12-defend-damage-modify-percent"
	RelicSystemAbility_R_ATTACK_STIFF_DURATION_VALUE RelicSystemAbility = "r-attack-stiff-duration-value"
	RelicSystemAbility_R_DEFEND_STIFF_DURATION_VALUE RelicSystemAbility = "r-defend-stiff-duration-value"
	RelicSystemAbility_R_ATTACK_CONCENTRATE_VALUE RelicSystemAbility = "r-attack-concentrate-value"
	RelicSystemAbility_R_AOE_DEFEND_POWER_VALUE RelicSystemAbility = "r-aoe-defend-power-value"
	RelicSystemAbility_R_DEFEND_STRENGTH_CREATURE_VALUE RelicSystemAbility = "r-defend-strength-creature-value"
	RelicSystemAbility_R_ATTACK_PRECISE_CREATURE_VALUE RelicSystemAbility = "r-attack-precise-creature-value"
	RelicSystemAbility_R_ATTACK_AOE_PIERCE_VALUE RelicSystemAbility = "r-attack-aoe-pierce-value"
	RelicSystemAbility_R_ATTACK_ABNORMAL_HIT_VALUE RelicSystemAbility = "r-attack-abnormal-hit-value"
	RelicSystemAbility_R_DEFEND_ABNORMAL_DODGE_VALUE RelicSystemAbility = "r-defend-abnormal-dodge-value"
	RelicSystemAbility_R_SUPPORT_POWER_VALUE RelicSystemAbility = "r-support-power-value"
	RelicSystemAbility_DEFEND_CRITICAL_DAMAGE_VALUE RelicSystemAbility = "defend-critical-damage-value"
	RelicSystemAbility_ATTACK_ATTRIBUTE_BASE_PERCENT RelicSystemAbility = "attack-attribute-base-percent"
	RelicSystemAbility_ATTACK_CRITICAL_DAMAGE_PERCENT RelicSystemAbility = "attack-critical-damage-percent"
	RelicSystemAbility_ATTACK_DAMAGE_MODIFY_PERCENT RelicSystemAbility = "attack-damage-modify-percent"
	RelicSystemAbility_ATTACK_CRITICAL_BASE_PERCENT RelicSystemAbility = "attack-critical-base-percent"
	RelicSystemAbility_ATTACK_ABNORMAL_HIT_VALUE RelicSystemAbility = "attack-abnormal-hit-value"
	RelicSystemAbility_DEFEND_ABNORMAL_RESISTANCE_VALUE RelicSystemAbility = "defend-abnormal-resistance-value"
)

func (t *RelicSystemAbility) UnmarshalText(text []byte) error {
	*t = RelicSystemAbility(string(text))
	return nil
}

