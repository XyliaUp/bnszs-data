package game

import (
	"bnszs-data/models"
)

// ItemImproveOption 模型
type ItemImproveOption struct {
	models.Record
	Id                     int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Level                  int8 `bns:"level;key:true;required:true;min:1;max:127" json:"level" xml:"level,attr"`
	Alias                  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	SuccessionGroup        int32 `bns:"succession-group;min:-2147483647;default:0" json:"succession-group" xml:"succession-group,attr"`
	Ability                ItemImproveOptionAbility `bns:"ability;max:0;default:none" json:"ability" xml:"ability,attr"`
	AbilityValue           int32 `bns:"ability-value;default:0" json:"ability-value" xml:"ability-value,attr"`
	Effect                 string `bns:"effect;max:0" json:"effect" xml:"effect,attr"`
	EffectDescription      string `bns:"effect-description;max:0" json:"effect-description" xml:"effect-description,attr"`
	SkillModifyInfoGroup   []string `bns:"skill-modify-info-group;repeat:10;max:0" json:"skill-modify-info-group" xml:"skill-modify-info-group,attr"`
	AdditionalDescription  string `bns:"additional-description;max:0" json:"additional-description" xml:"additional-description,attr"`
	DrawOptionIcon         models.Icon `bns:"draw-option-icon;max:32767;default:none" json:"draw-option-icon" xml:"draw-option-icon,attr"`
}

// 指定表名
func (ItemImproveOption) TableName() string {
	return "ItemImproveOptionData.xml"
}

// 指定版本
func (ItemImproveOption) TableVersion() string {
	return "5.0"
}


// ItemImproveOptionAbility 枚举类型定义
type ItemImproveOptionAbility string

const (
	ItemImproveOptionAbility_NONE ItemImproveOptionAbility = "none"
	ItemImproveOptionAbility_ATTACK_POWER_EQUIP_MIN_AND_MAX ItemImproveOptionAbility = "attack-power-equip-min-and-max"
	ItemImproveOptionAbility_DEFEND_POWER_EQUIP_VALUE ItemImproveOptionAbility = "defend-power-equip-value"
	ItemImproveOptionAbility_DEFEND_RESIST_POWER_EQUIP_VALUE ItemImproveOptionAbility = "defend-resist-power-equip-value"
	ItemImproveOptionAbility_ATTACK_HIT_BASE_PERCENT ItemImproveOptionAbility = "attack-hit-base-percent"
	ItemImproveOptionAbility_ATTACK_HIT_VALUE ItemImproveOptionAbility = "attack-hit-value"
	ItemImproveOptionAbility_ATTACK_CRITICAL_BASE_PERCENT ItemImproveOptionAbility = "attack-critical-base-percent"
	ItemImproveOptionAbility_ATTACK_CRITICAL_VALUE ItemImproveOptionAbility = "attack-critical-value"
	ItemImproveOptionAbility_DEFEND_CRITICAL_BASE_PERCENT ItemImproveOptionAbility = "defend-critical-base-percent"
	ItemImproveOptionAbility_DEFEND_CRITICAL_VALUE ItemImproveOptionAbility = "defend-critical-value"
	ItemImproveOptionAbility_DEFEND_DODGE_BASE_PERCENT ItemImproveOptionAbility = "defend-dodge-base-percent"
	ItemImproveOptionAbility_DEFEND_DODGE_VALUE ItemImproveOptionAbility = "defend-dodge-value"
	ItemImproveOptionAbility_DEFEND_PARRY_BASE_PERCENT ItemImproveOptionAbility = "defend-parry-base-percent"
	ItemImproveOptionAbility_DEFEND_PARRY_VALUE ItemImproveOptionAbility = "defend-parry-value"
	ItemImproveOptionAbility_ATTACK_STIFF_DURATION_BASE_PERCENT ItemImproveOptionAbility = "attack-stiff-duration-base-percent"
	ItemImproveOptionAbility_ATTACK_STIFF_DURATION_VALUE ItemImproveOptionAbility = "attack-stiff-duration-value"
	ItemImproveOptionAbility_DEFEND_STIFF_DURATION_BASE_PERCENT ItemImproveOptionAbility = "defend-stiff-duration-base-percent"
	ItemImproveOptionAbility_DEFEND_STIFF_DURATION_VALUE ItemImproveOptionAbility = "defend-stiff-duration-value"
	ItemImproveOptionAbility_CAST_DURATION_BASE_PERCENT ItemImproveOptionAbility = "cast-duration-base-percent"
	ItemImproveOptionAbility_CAST_DURATION_VALUE ItemImproveOptionAbility = "cast-duration-value"
	ItemImproveOptionAbility_DEFEND_PHYSICAL_DAMAGE_REDUCE_PERCENT ItemImproveOptionAbility = "defend-physical-damage-reduce-percent"
	ItemImproveOptionAbility_DEFEND_FORCE_DAMAGE_REDUCE_PERCENT ItemImproveOptionAbility = "defend-force-damage-reduce-percent"
	ItemImproveOptionAbility_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attack-damage-modify-percent"
	ItemImproveOptionAbility_ATTACK_DAMAGE_MODIFY_DIFF ItemImproveOptionAbility = "attack-damage-modify-diff"
	ItemImproveOptionAbility_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "defend-damage-modify-percent"
	ItemImproveOptionAbility_DEFEND_DAMAGE_MODIFY_DIFF ItemImproveOptionAbility = "defend-damage-modify-diff"
	ItemImproveOptionAbility_MAX_HP ItemImproveOptionAbility = "max-hp"
	ItemImproveOptionAbility_HP_REGEN ItemImproveOptionAbility = "hp-regen"
	ItemImproveOptionAbility_HP_REGEN_COMBAT ItemImproveOptionAbility = "hp-regen-combat"
	ItemImproveOptionAbility_ATTACK_PIERCE_VALUE ItemImproveOptionAbility = "attack-pierce-value"
	ItemImproveOptionAbility_ATTACK_CONCENTRATE_VALUE ItemImproveOptionAbility = "attack-concentrate-value"
	ItemImproveOptionAbility_DEFEND_PERFECT_PARRY_REDUCE_PERCENT ItemImproveOptionAbility = "defend-perfect-parry-reduce-percent"
	ItemImproveOptionAbility_DEFEND_COUNTER_REDUCE_PERCENT ItemImproveOptionAbility = "defend-counter-reduce-percent"
	ItemImproveOptionAbility_ATTACK_CRITICAL_DAMAGE_PERCENT ItemImproveOptionAbility = "attack-critical-damage-percent"
	ItemImproveOptionAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_EQUIP_MIN_AND_MAX ItemImproveOptionAbility = "pve-boss-level-npc-attack-power-equip-min-and-max"
	ItemImproveOptionAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_EQUIP_VALUE ItemImproveOptionAbility = "pve-boss-level-npc-defend-power-equip-value"
	ItemImproveOptionAbility_PVP_ATTACK_POWER_EQUIP_MIN_AND_MAX ItemImproveOptionAbility = "pvp-attack-power-equip-min-and-max"
	ItemImproveOptionAbility_PVP_DEFEND_POWER_EQUIP_VALUE ItemImproveOptionAbility = "pvp-defend-power-equip-value"
	ItemImproveOptionAbility_ATTACK_CRITICAL_DAMAGE_VALUE ItemImproveOptionAbility = "attack-critical-damage-value"
	ItemImproveOptionAbility_MAX_GUARD_GAUGE ItemImproveOptionAbility = "max-guard-gauge"
	ItemImproveOptionAbility_ATTACK_ATTRIBUTE_VALUE ItemImproveOptionAbility = "attack-attribute-value"
	ItemImproveOptionAbility_R_ATTACK_STIFF_DURATION_EQUIP_VALUE ItemImproveOptionAbility = "r-attack-stiff-duration-equip-value"
	ItemImproveOptionAbility_R_DEFEND_STIFF_DURATION_EQUIP_VALUE ItemImproveOptionAbility = "r-defend-stiff-duration-equip-value"
	ItemImproveOptionAbility_R_AOE_DEFEND_POWER_VALUE_EQUIP ItemImproveOptionAbility = "r-aoe-defend-power-value-equip"
	ItemImproveOptionAbility_R_HEAL_POWER_EQUIP_VALUE ItemImproveOptionAbility = "r-heal-power-equip-value"
	ItemImproveOptionAbility_R_DEFEND_STRENGTH_EQUIP_VALUE ItemImproveOptionAbility = "r-defend-strength-equip-value"
	ItemImproveOptionAbility_R_ATTACK_PRECISE_EQUIP_VALUE ItemImproveOptionAbility = "r-attack-precise-equip-value"
	ItemImproveOptionAbility_R_ATTACK_AOE_PIERCE_VALUE_EQUIP ItemImproveOptionAbility = "r-attack-aoe-pierce-value-equip"
	ItemImproveOptionAbility_R_ATTACK_ABNORMAL_HIT_EQUIP_VALUE ItemImproveOptionAbility = "r-attack-abnormal-hit-equip-value"
	ItemImproveOptionAbility_R_DEFEND_ABNORMAL_DODGE_EQUIP_VALUE ItemImproveOptionAbility = "r-defend-abnormal-dodge-equip-value"
	ItemImproveOptionAbility_R_SUPPORT_POWER_EQUIP_VALUE ItemImproveOptionAbility = "r-support-power-equip-value"
	ItemImproveOptionAbility_R_HYPERMOVE_POWER_EQUIP_VALUE ItemImproveOptionAbility = "r-hypermove-power-equip-value"
	ItemImproveOptionAbility_ATTACK_ATTRIBUTE_BASE_PERCENT ItemImproveOptionAbility = "attack-attribute-base-percent"
	ItemImproveOptionAbility_DEFEND_DIFFICULTY_TYPE_DAMAGE_REDUCE_PERCENT ItemImproveOptionAbility = "defend-difficulty-type-damage-reduce-percent"
	ItemImproveOptionAbility_ATTACK_ATTRIBUTE_VALUE_EQUIP ItemImproveOptionAbility = "attack-attribute-value-equip"
	ItemImproveOptionAbility_ABNORMAL_ATTACK_POWER_VALUE_EQUIP ItemImproveOptionAbility = "abnormal-attack-power-value-equip"
	ItemImproveOptionAbility_ABNORMAL_DEFEND_POWER_VALUE ItemImproveOptionAbility = "abnormal-defend-power-value"
	ItemImproveOptionAbility_HEAL_POWER_VALUE ItemImproveOptionAbility = "heal-power-value"
	ItemImproveOptionAbility_ATTACK_CRITICAL_DAMAGE_VALUE_EQUIP ItemImproveOptionAbility = "attack-critical-damage-value-equip"
	ItemImproveOptionAbility_ATTACK_PIERCE_BASE_PERCENT ItemImproveOptionAbility = "attack-pierce-base-percent"
	ItemImproveOptionAbility_ABNORMAL_ATTACK_BASE_PERCENT ItemImproveOptionAbility = "abnormal-attack-base-percent"
	ItemImproveOptionAbility_ABNORMAL_ATTACK_POWER_VALUE ItemImproveOptionAbility = "abnormal-attack-power-value"
	ItemImproveOptionAbility_ABNORMAL_DEFEND_BASE_PERCENT ItemImproveOptionAbility = "abnormal-defend-base-percent"
	ItemImproveOptionAbility_HEAL_POWER_BASE_PERCENT ItemImproveOptionAbility = "heal-power-base-percent"
	ItemImproveOptionAbility_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "race-type-1-attack-damage-modify-percent"
	ItemImproveOptionAbility_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "race-type-2-attack-damage-modify-percent"
	ItemImproveOptionAbility_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "race-type-3-attack-damage-modify-percent"
	ItemImproveOptionAbility_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "race-type-4-attack-damage-modify-percent"
	ItemImproveOptionAbility_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "race-type-5-attack-damage-modify-percent"
	ItemImproveOptionAbility_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "race-type-6-attack-damage-modify-percent"
	ItemImproveOptionAbility_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "race-type-7-attack-damage-modify-percent"
	ItemImproveOptionAbility_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "race-type-1-defend-damage-modify-percent"
	ItemImproveOptionAbility_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "race-type-2-defend-damage-modify-percent"
	ItemImproveOptionAbility_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "race-type-3-defend-damage-modify-percent"
	ItemImproveOptionAbility_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "race-type-4-defend-damage-modify-percent"
	ItemImproveOptionAbility_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "race-type-5-defend-damage-modify-percent"
	ItemImproveOptionAbility_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "race-type-6-defend-damage-modify-percent"
	ItemImproveOptionAbility_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "race-type-7-defend-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-1-attack-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-2-attack-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-3-attack-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-4-attack-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-5-attack-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-6-attack-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-7-attack-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-8-attack-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-9-attack-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-10-attack-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-11-attack-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-12-attack-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-1-defend-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-2-defend-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-3-defend-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-4-defend-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-5-defend-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-6-defend-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-7-defend-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-8-defend-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-9-defend-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-10-defend-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-11-defend-damage-modify-percent"
	ItemImproveOptionAbility_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT ItemImproveOptionAbility = "attribute-type-12-defend-damage-modify-percent"
	ItemImproveOptionAbility_DEFEND_CRITICAL_DAMAGE_VALUE ItemImproveOptionAbility = "defend-critical-damage-value"
	ItemImproveOptionAbility_DEFEND_CRITICAL_DAMAGE_VALUE_EQUIP ItemImproveOptionAbility = "defend-critical-damage-value-equip"
	ItemImproveOptionAbility_ATTACK_PARRY_PIERCE_PERCENT ItemImproveOptionAbility = "attack-parry-pierce-percent"
	ItemImproveOptionAbility_DEFEND_CRITICAL_DAMAGE_PERCENT ItemImproveOptionAbility = "defend-critical-damage-percent"
	ItemImproveOptionAbility_JOB_ABILITY_1 ItemImproveOptionAbility = "job-ability-1"
	ItemImproveOptionAbility_JOB_ABILITY_2 ItemImproveOptionAbility = "job-ability-2"
	ItemImproveOptionAbility_HEAL_POWER_DIFF ItemImproveOptionAbility = "heal-power-diff"
	ItemImproveOptionAbility_AOE_DEFEND_BASE_PERCENT ItemImproveOptionAbility = "aoe-defend-base-percent"
	ItemImproveOptionAbility_AOE_DEFEND_POWER_VALUE ItemImproveOptionAbility = "aoe-defend-power-value"
	ItemImproveOptionAbility_HATE_POWER_EQUIP_VALUE ItemImproveOptionAbility = "hate-power-equip-value"
	ItemImproveOptionAbility_ADDITIONAL_EXP_DIFF_BY_KILL ItemImproveOptionAbility = "additional-exp-diff-by-kill"
	ItemImproveOptionAbility_ADDITIONAL_EXP_PERCENT_BY_KILL ItemImproveOptionAbility = "additional-exp-percent-by-kill"
	ItemImproveOptionAbility_ATTACK_ABNORMAL_HIT_EQUIP_VALUE ItemImproveOptionAbility = "attack-abnormal-hit-equip-value"
	ItemImproveOptionAbility_DEFEND_ABNORMAL_RESISTANCE_EQUIP_VALUE ItemImproveOptionAbility = "defend-abnormal-resistance-equip-value"
)

func (t *ItemImproveOptionAbility) UnmarshalText(text []byte) error {
	*t = ItemImproveOptionAbility(string(text))
	return nil
}

