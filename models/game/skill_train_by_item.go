package game

import (
	"bnszs-data/models"
)

// SkillTrainByItem 模型
type SkillTrainByItem struct {
	models.Record
	Id                            int16 `bns:"id;key:true;required:true;min:1;max:30000" json:"id" xml:"id,attr"`
	Alias                         string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher                     SkillTrainByItemPublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	MainOriginSkill               string `bns:"main-origin-skill;max:0" json:"main-origin-skill" xml:"main-origin-skill,attr"`
	MainChangeSkill               string `bns:"main-change-skill;max:0" json:"main-change-skill" xml:"main-change-skill,attr"`
	SubOriginSkill                []string `bns:"sub-origin-skill;repeat:5;max:0" json:"sub-origin-skill" xml:"sub-origin-skill,attr"`
	SubChangeSkill                []string `bns:"sub-change-skill;repeat:5;max:0" json:"sub-change-skill" xml:"sub-change-skill,attr"`
	Icon                          models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
	Description                   string `bns:"description;max:0" json:"description" xml:"description,attr"`
	ItemEquipType                 SkillTrainByItemItemEquipType `bns:"item-equip-type;max:0;default:none" json:"item-equip-type" xml:"item-equip-type,attr"`
	Job                           models.JobSeq `bns:"job;max:0;default:job-none" json:"job" xml:"job,attr"`
	ExtractSkillTrainByItem       string `bns:"extract-skill-train-by-item;max:0" json:"extract-skill-train-by-item" xml:"extract-skill-train-by-item,attr"`
	Ability                       SkillTrainByItemAbility `bns:"ability;repeat:5;max:0;default:none" json:"ability" xml:"ability,attr"`
	AbilityValue                  []int32 `bns:"ability-value;repeat:5;max:1000000;default:0" json:"ability-value" xml:"ability-value,attr"`
	CharacterInfoPreviewPriority  int16 `bns:"character-info-preview-priority;min:-32768;max:32767;default:0" json:"character-info-preview-priority" xml:"character-info-preview-priority,attr"`
}

// 指定表名
func (SkillTrainByItem) TableName() string {
	return "SkillTrainByItemData.xml"
}

// 指定版本
func (SkillTrainByItem) TableVersion() string {
	return "7.0"
}


// SkillTrainByItemPublisher 枚举类型定义
type SkillTrainByItemPublisher string

const (
	SkillTrainByItemPublisher_NONE SkillTrainByItemPublisher = "NONE"
	SkillTrainByItemPublisher_NCK SkillTrainByItemPublisher = "NCK"
	SkillTrainByItemPublisher_NCA SkillTrainByItemPublisher = "NCA"
	SkillTrainByItemPublisher_NCJ SkillTrainByItemPublisher = "NCJ"
	SkillTrainByItemPublisher_NCT SkillTrainByItemPublisher = "NCT"
	SkillTrainByItemPublisher_INV SkillTrainByItemPublisher = "INV"
	SkillTrainByItemPublisher_TX SkillTrainByItemPublisher = "TX"
	SkillTrainByItemPublisher_NCK_NEO_GOLD SkillTrainByItemPublisher = "NCK_NEO_GOLD"
)

func (t *SkillTrainByItemPublisher) UnmarshalText(text []byte) error {
	*t = SkillTrainByItemPublisher(string(text))
	return nil
}


// SkillTrainByItemItemEquipType 枚举类型定义
type SkillTrainByItemItemEquipType string

const (
	SkillTrainByItemItemEquipType_NONE SkillTrainByItemItemEquipType = "none"
	SkillTrainByItemItemEquipType_WEAPON SkillTrainByItemItemEquipType = "weapon"
	SkillTrainByItemItemEquipType_COSTUME SkillTrainByItemItemEquipType = "costume"
	SkillTrainByItemItemEquipType_EARRING SkillTrainByItemItemEquipType = "earring"
	SkillTrainByItemItemEquipType_EYEGLASS SkillTrainByItemItemEquipType = "eyeglass"
	SkillTrainByItemItemEquipType_HAT SkillTrainByItemItemEquipType = "hat"
	SkillTrainByItemItemEquipType_RING SkillTrainByItemItemEquipType = "ring"
	SkillTrainByItemItemEquipType_NECKLACE SkillTrainByItemItemEquipType = "necklace"
	SkillTrainByItemItemEquipType_GEM_1 SkillTrainByItemItemEquipType = "gem-1"
	SkillTrainByItemItemEquipType_GEM_2 SkillTrainByItemItemEquipType = "gem-2"
	SkillTrainByItemItemEquipType_GEM_3 SkillTrainByItemItemEquipType = "gem-3"
	SkillTrainByItemItemEquipType_GEM_4 SkillTrainByItemItemEquipType = "gem-4"
	SkillTrainByItemItemEquipType_GEM_5 SkillTrainByItemItemEquipType = "gem-5"
	SkillTrainByItemItemEquipType_GEM_6 SkillTrainByItemItemEquipType = "gem-6"
	SkillTrainByItemItemEquipType_GEM_7 SkillTrainByItemItemEquipType = "gem-7"
	SkillTrainByItemItemEquipType_GEM_8 SkillTrainByItemItemEquipType = "gem-8"
	SkillTrainByItemItemEquipType_ATTACH SkillTrainByItemItemEquipType = "attach"
	SkillTrainByItemItemEquipType_BELT SkillTrainByItemItemEquipType = "belt"
	SkillTrainByItemItemEquipType_BRACELET SkillTrainByItemItemEquipType = "bracelet"
	SkillTrainByItemItemEquipType_SOUL SkillTrainByItemItemEquipType = "soul"
	SkillTrainByItemItemEquipType_SOUL_2 SkillTrainByItemItemEquipType = "soul-2"
	SkillTrainByItemItemEquipType_GLOVES SkillTrainByItemItemEquipType = "gloves"
	SkillTrainByItemItemEquipType_PET_1 SkillTrainByItemItemEquipType = "pet-1"
	SkillTrainByItemItemEquipType_PET_2 SkillTrainByItemItemEquipType = "pet-2"
	SkillTrainByItemItemEquipType_RUNE_1 SkillTrainByItemItemEquipType = "rune-1"
	SkillTrainByItemItemEquipType_RUNE_2 SkillTrainByItemItemEquipType = "rune-2"
	SkillTrainByItemItemEquipType_NOVA SkillTrainByItemItemEquipType = "nova"
	SkillTrainByItemItemEquipType_BADGE_1_PREMIUM SkillTrainByItemItemEquipType = "badge-1-premium"
	SkillTrainByItemItemEquipType_BADGE_2_PREMIUM SkillTrainByItemItemEquipType = "badge-2-premium"
	SkillTrainByItemItemEquipType_BADGE_3_PREMIUM SkillTrainByItemItemEquipType = "badge-3-premium"
	SkillTrainByItemItemEquipType_BADGE_1_NORMAL SkillTrainByItemItemEquipType = "badge-1-normal"
	SkillTrainByItemItemEquipType_BADGE_2_NORMAL SkillTrainByItemItemEquipType = "badge-2-normal"
	SkillTrainByItemItemEquipType_BADGE_3_NORMAL SkillTrainByItemItemEquipType = "badge-3-normal"
	SkillTrainByItemItemEquipType_BADGE_APPEARANCE SkillTrainByItemItemEquipType = "badge-appearance"
	SkillTrainByItemItemEquipType_VEHICLE SkillTrainByItemItemEquipType = "vehicle"
	SkillTrainByItemItemEquipType_NORMAL_STATE_APPEARANCE SkillTrainByItemItemEquipType = "normal-state-appearance"
	SkillTrainByItemItemEquipType_IDLE_STATE_APPEARANCE SkillTrainByItemItemEquipType = "idle-state-appearance"
	SkillTrainByItemItemEquipType_CHATTING_SYMBOL SkillTrainByItemItemEquipType = "chatting-symbol"
	SkillTrainByItemItemEquipType_PORTRAIT_APPEARANCE SkillTrainByItemItemEquipType = "portrait-appearance"
	SkillTrainByItemItemEquipType_HYPERMOVE_APPEARANCE SkillTrainByItemItemEquipType = "hypermove-appearance"
	SkillTrainByItemItemEquipType_NAME_PLATE_APPEARANCE SkillTrainByItemItemEquipType = "name-plate-appearance"
	SkillTrainByItemItemEquipType_SPEECH_BUBBLE_APPEARANCE SkillTrainByItemItemEquipType = "speech-bubble-appearance"
	SkillTrainByItemItemEquipType_TALK_SOCIAL SkillTrainByItemItemEquipType = "talk-social"
	SkillTrainByItemItemEquipType_ARMLET_1 SkillTrainByItemItemEquipType = "armlet-1"
	SkillTrainByItemItemEquipType_ARMLET_2 SkillTrainByItemItemEquipType = "armlet-2"
)

func (t *SkillTrainByItemItemEquipType) UnmarshalText(text []byte) error {
	*t = SkillTrainByItemItemEquipType(string(text))
	return nil
}


// SkillTrainByItemAbility 枚举类型定义
type SkillTrainByItemAbility string

const (
	SkillTrainByItemAbility_NONE SkillTrainByItemAbility = "none"
	SkillTrainByItemAbility_ATTACK_POWER_EQUIP_MIN_AND_MAX SkillTrainByItemAbility = "attack-power-equip-min-and-max"
	SkillTrainByItemAbility_DEFEND_POWER_EQUIP_VALUE SkillTrainByItemAbility = "defend-power-equip-value"
	SkillTrainByItemAbility_DEFEND_RESIST_POWER_EQUIP_VALUE SkillTrainByItemAbility = "defend-resist-power-equip-value"
	SkillTrainByItemAbility_ATTACK_HIT_BASE_PERCENT SkillTrainByItemAbility = "attack-hit-base-percent"
	SkillTrainByItemAbility_ATTACK_HIT_VALUE SkillTrainByItemAbility = "attack-hit-value"
	SkillTrainByItemAbility_ATTACK_CRITICAL_BASE_PERCENT SkillTrainByItemAbility = "attack-critical-base-percent"
	SkillTrainByItemAbility_ATTACK_CRITICAL_VALUE SkillTrainByItemAbility = "attack-critical-value"
	SkillTrainByItemAbility_DEFEND_CRITICAL_BASE_PERCENT SkillTrainByItemAbility = "defend-critical-base-percent"
	SkillTrainByItemAbility_DEFEND_CRITICAL_VALUE SkillTrainByItemAbility = "defend-critical-value"
	SkillTrainByItemAbility_DEFEND_DODGE_BASE_PERCENT SkillTrainByItemAbility = "defend-dodge-base-percent"
	SkillTrainByItemAbility_DEFEND_DODGE_VALUE SkillTrainByItemAbility = "defend-dodge-value"
	SkillTrainByItemAbility_DEFEND_PARRY_BASE_PERCENT SkillTrainByItemAbility = "defend-parry-base-percent"
	SkillTrainByItemAbility_DEFEND_PARRY_VALUE SkillTrainByItemAbility = "defend-parry-value"
	SkillTrainByItemAbility_ATTACK_STIFF_DURATION_BASE_PERCENT SkillTrainByItemAbility = "attack-stiff-duration-base-percent"
	SkillTrainByItemAbility_ATTACK_STIFF_DURATION_VALUE SkillTrainByItemAbility = "attack-stiff-duration-value"
	SkillTrainByItemAbility_DEFEND_STIFF_DURATION_BASE_PERCENT SkillTrainByItemAbility = "defend-stiff-duration-base-percent"
	SkillTrainByItemAbility_DEFEND_STIFF_DURATION_VALUE SkillTrainByItemAbility = "defend-stiff-duration-value"
	SkillTrainByItemAbility_CAST_DURATION_BASE_PERCENT SkillTrainByItemAbility = "cast-duration-base-percent"
	SkillTrainByItemAbility_CAST_DURATION_VALUE SkillTrainByItemAbility = "cast-duration-value"
	SkillTrainByItemAbility_DEFEND_PHYSICAL_DAMAGE_REDUCE_PERCENT SkillTrainByItemAbility = "defend-physical-damage-reduce-percent"
	SkillTrainByItemAbility_DEFEND_FORCE_DAMAGE_REDUCE_PERCENT SkillTrainByItemAbility = "defend-force-damage-reduce-percent"
	SkillTrainByItemAbility_ATTACK_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attack-damage-modify-percent"
	SkillTrainByItemAbility_ATTACK_DAMAGE_MODIFY_DIFF SkillTrainByItemAbility = "attack-damage-modify-diff"
	SkillTrainByItemAbility_DEFEND_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "defend-damage-modify-percent"
	SkillTrainByItemAbility_DEFEND_DAMAGE_MODIFY_DIFF SkillTrainByItemAbility = "defend-damage-modify-diff"
	SkillTrainByItemAbility_MAX_HP SkillTrainByItemAbility = "max-hp"
	SkillTrainByItemAbility_HP_REGEN SkillTrainByItemAbility = "hp-regen"
	SkillTrainByItemAbility_HP_REGEN_COMBAT SkillTrainByItemAbility = "hp-regen-combat"
	SkillTrainByItemAbility_ATTACK_PIERCE_VALUE SkillTrainByItemAbility = "attack-pierce-value"
	SkillTrainByItemAbility_ATTACK_CONCENTRATE_VALUE SkillTrainByItemAbility = "attack-concentrate-value"
	SkillTrainByItemAbility_DEFEND_PERFECT_PARRY_REDUCE_PERCENT SkillTrainByItemAbility = "defend-perfect-parry-reduce-percent"
	SkillTrainByItemAbility_DEFEND_COUNTER_REDUCE_PERCENT SkillTrainByItemAbility = "defend-counter-reduce-percent"
	SkillTrainByItemAbility_ATTACK_CRITICAL_DAMAGE_PERCENT SkillTrainByItemAbility = "attack-critical-damage-percent"
	SkillTrainByItemAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_EQUIP_MIN_AND_MAX SkillTrainByItemAbility = "pve-boss-level-npc-attack-power-equip-min-and-max"
	SkillTrainByItemAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_EQUIP_VALUE SkillTrainByItemAbility = "pve-boss-level-npc-defend-power-equip-value"
	SkillTrainByItemAbility_PVP_ATTACK_POWER_EQUIP_MIN_AND_MAX SkillTrainByItemAbility = "pvp-attack-power-equip-min-and-max"
	SkillTrainByItemAbility_PVP_DEFEND_POWER_EQUIP_VALUE SkillTrainByItemAbility = "pvp-defend-power-equip-value"
	SkillTrainByItemAbility_ATTACK_CRITICAL_DAMAGE_VALUE SkillTrainByItemAbility = "attack-critical-damage-value"
	SkillTrainByItemAbility_MAX_GUARD_GAUGE SkillTrainByItemAbility = "max-guard-gauge"
	SkillTrainByItemAbility_ATTACK_ATTRIBUTE_VALUE SkillTrainByItemAbility = "attack-attribute-value"
	SkillTrainByItemAbility_R_ATTACK_STIFF_DURATION_EQUIP_VALUE SkillTrainByItemAbility = "r-attack-stiff-duration-equip-value"
	SkillTrainByItemAbility_R_DEFEND_STIFF_DURATION_EQUIP_VALUE SkillTrainByItemAbility = "r-defend-stiff-duration-equip-value"
	SkillTrainByItemAbility_R_AOE_DEFEND_POWER_VALUE_EQUIP SkillTrainByItemAbility = "r-aoe-defend-power-value-equip"
	SkillTrainByItemAbility_R_HEAL_POWER_EQUIP_VALUE SkillTrainByItemAbility = "r-heal-power-equip-value"
	SkillTrainByItemAbility_R_DEFEND_STRENGTH_EQUIP_VALUE SkillTrainByItemAbility = "r-defend-strength-equip-value"
	SkillTrainByItemAbility_R_ATTACK_PRECISE_EQUIP_VALUE SkillTrainByItemAbility = "r-attack-precise-equip-value"
	SkillTrainByItemAbility_R_ATTACK_AOE_PIERCE_VALUE_EQUIP SkillTrainByItemAbility = "r-attack-aoe-pierce-value-equip"
	SkillTrainByItemAbility_R_ATTACK_ABNORMAL_HIT_EQUIP_VALUE SkillTrainByItemAbility = "r-attack-abnormal-hit-equip-value"
	SkillTrainByItemAbility_R_DEFEND_ABNORMAL_DODGE_EQUIP_VALUE SkillTrainByItemAbility = "r-defend-abnormal-dodge-equip-value"
	SkillTrainByItemAbility_R_SUPPORT_POWER_EQUIP_VALUE SkillTrainByItemAbility = "r-support-power-equip-value"
	SkillTrainByItemAbility_R_HYPERMOVE_POWER_EQUIP_VALUE SkillTrainByItemAbility = "r-hypermove-power-equip-value"
	SkillTrainByItemAbility_ATTACK_ATTRIBUTE_BASE_PERCENT SkillTrainByItemAbility = "attack-attribute-base-percent"
	SkillTrainByItemAbility_DEFEND_DIFFICULTY_TYPE_DAMAGE_REDUCE_PERCENT SkillTrainByItemAbility = "defend-difficulty-type-damage-reduce-percent"
	SkillTrainByItemAbility_ATTACK_ATTRIBUTE_VALUE_EQUIP SkillTrainByItemAbility = "attack-attribute-value-equip"
	SkillTrainByItemAbility_ABNORMAL_ATTACK_POWER_VALUE_EQUIP SkillTrainByItemAbility = "abnormal-attack-power-value-equip"
	SkillTrainByItemAbility_ABNORMAL_DEFEND_POWER_VALUE SkillTrainByItemAbility = "abnormal-defend-power-value"
	SkillTrainByItemAbility_HEAL_POWER_VALUE SkillTrainByItemAbility = "heal-power-value"
	SkillTrainByItemAbility_ATTACK_CRITICAL_DAMAGE_VALUE_EQUIP SkillTrainByItemAbility = "attack-critical-damage-value-equip"
	SkillTrainByItemAbility_ATTACK_PIERCE_BASE_PERCENT SkillTrainByItemAbility = "attack-pierce-base-percent"
	SkillTrainByItemAbility_ABNORMAL_ATTACK_BASE_PERCENT SkillTrainByItemAbility = "abnormal-attack-base-percent"
	SkillTrainByItemAbility_ABNORMAL_ATTACK_POWER_VALUE SkillTrainByItemAbility = "abnormal-attack-power-value"
	SkillTrainByItemAbility_ABNORMAL_DEFEND_BASE_PERCENT SkillTrainByItemAbility = "abnormal-defend-base-percent"
	SkillTrainByItemAbility_HEAL_POWER_BASE_PERCENT SkillTrainByItemAbility = "heal-power-base-percent"
	SkillTrainByItemAbility_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "race-type-1-attack-damage-modify-percent"
	SkillTrainByItemAbility_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "race-type-2-attack-damage-modify-percent"
	SkillTrainByItemAbility_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "race-type-3-attack-damage-modify-percent"
	SkillTrainByItemAbility_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "race-type-4-attack-damage-modify-percent"
	SkillTrainByItemAbility_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "race-type-5-attack-damage-modify-percent"
	SkillTrainByItemAbility_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "race-type-6-attack-damage-modify-percent"
	SkillTrainByItemAbility_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "race-type-7-attack-damage-modify-percent"
	SkillTrainByItemAbility_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "race-type-1-defend-damage-modify-percent"
	SkillTrainByItemAbility_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "race-type-2-defend-damage-modify-percent"
	SkillTrainByItemAbility_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "race-type-3-defend-damage-modify-percent"
	SkillTrainByItemAbility_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "race-type-4-defend-damage-modify-percent"
	SkillTrainByItemAbility_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "race-type-5-defend-damage-modify-percent"
	SkillTrainByItemAbility_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "race-type-6-defend-damage-modify-percent"
	SkillTrainByItemAbility_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "race-type-7-defend-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-1-attack-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-2-attack-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-3-attack-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-4-attack-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-5-attack-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-6-attack-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-7-attack-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-8-attack-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-9-attack-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-10-attack-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-11-attack-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-12-attack-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-1-defend-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-2-defend-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-3-defend-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-4-defend-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-5-defend-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-6-defend-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-7-defend-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-8-defend-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-9-defend-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-10-defend-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-11-defend-damage-modify-percent"
	SkillTrainByItemAbility_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT SkillTrainByItemAbility = "attribute-type-12-defend-damage-modify-percent"
	SkillTrainByItemAbility_DEFEND_CRITICAL_DAMAGE_VALUE SkillTrainByItemAbility = "defend-critical-damage-value"
	SkillTrainByItemAbility_DEFEND_CRITICAL_DAMAGE_VALUE_EQUIP SkillTrainByItemAbility = "defend-critical-damage-value-equip"
	SkillTrainByItemAbility_ATTACK_PARRY_PIERCE_PERCENT SkillTrainByItemAbility = "attack-parry-pierce-percent"
	SkillTrainByItemAbility_DEFEND_CRITICAL_DAMAGE_PERCENT SkillTrainByItemAbility = "defend-critical-damage-percent"
	SkillTrainByItemAbility_JOB_ABILITY_1 SkillTrainByItemAbility = "job-ability-1"
	SkillTrainByItemAbility_JOB_ABILITY_2 SkillTrainByItemAbility = "job-ability-2"
	SkillTrainByItemAbility_HEAL_POWER_DIFF SkillTrainByItemAbility = "heal-power-diff"
	SkillTrainByItemAbility_AOE_DEFEND_BASE_PERCENT SkillTrainByItemAbility = "aoe-defend-base-percent"
	SkillTrainByItemAbility_AOE_DEFEND_POWER_VALUE SkillTrainByItemAbility = "aoe-defend-power-value"
	SkillTrainByItemAbility_HATE_POWER_EQUIP_VALUE SkillTrainByItemAbility = "hate-power-equip-value"
	SkillTrainByItemAbility_ADDITIONAL_EXP_DIFF_BY_KILL SkillTrainByItemAbility = "additional-exp-diff-by-kill"
	SkillTrainByItemAbility_ADDITIONAL_EXP_PERCENT_BY_KILL SkillTrainByItemAbility = "additional-exp-percent-by-kill"
	SkillTrainByItemAbility_ATTACK_ABNORMAL_HIT_EQUIP_VALUE SkillTrainByItemAbility = "attack-abnormal-hit-equip-value"
	SkillTrainByItemAbility_DEFEND_ABNORMAL_RESISTANCE_EQUIP_VALUE SkillTrainByItemAbility = "defend-abnormal-resistance-equip-value"
)

func (t *SkillTrainByItemAbility) UnmarshalText(text []byte) error {
	*t = SkillTrainByItemAbility(string(text))
	return nil
}

