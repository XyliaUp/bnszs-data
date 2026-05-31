package game

import (
	"bnszs-data/models"
)

// Itemspirit 模型
type Itemspirit struct {
	models.Record
	Alias                        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Id                           int32 `bns:"id;key:true;required:true;min:-2147483647" json:"id" xml:"id,attr"`
	Level                        int8 `bns:"level;key:true;required:true;min:-128;max:127" json:"level" xml:"level,attr"`
	MainIngredient               string `bns:"main-ingredient;max:0" json:"main-ingredient" xml:"main-ingredient,attr"`
	ApplicablePart               ItemspiritApplicablePart `bns:"applicable-part;repeat:4;max:0;default:none" json:"applicable-part" xml:"applicable-part,attr"`
	UseRandomAbilityValue        bool `bns:"use-random-ability-value;max:0;default:n" json:"use-random-ability-value" xml:"use-random-ability-value,attr"`
	SuccessProbability           int8 `bns:"success-probability;max:100;default:0" json:"success-probability" xml:"success-probability,attr"`
	MoneyCost                    int32 `bns:"money-cost;max:2000000000;default:0" json:"money-cost" xml:"money-cost,attr"`
	DistributionType             string `bns:"distribution-type;max:0" json:"distribution-type" xml:"distribution-type,attr"`
	FixedIngredient              []string `bns:"fixed-ingredient;repeat:8;max:0" json:"fixed-ingredient" xml:"fixed-ingredient,attr"`
	FixedIngredientStackCount    []int16 `bns:"fixed-ingredient-stack-count;repeat:8;max:1000;default:0" json:"fixed-ingredient-stack-count" xml:"fixed-ingredient-stack-count,attr"`
	AttachAbility                ItemspiritAttachAbility `bns:"attach-ability;repeat:10;max:0;default:none" json:"attach-ability" xml:"attach-ability,attr"`
	AttachAbilityTotalCount      int8 `bns:"attach-ability-total_count;min:-128;max:127;default:0" json:"attach-ability-total_count" xml:"attach-ability-total_count,attr"`
	AbilityMin                   []int32 `bns:"ability-min;repeat:10;min:-2147483647;default:0" json:"ability-min" xml:"ability-min,attr"`
	AbilityMax                   []int32 `bns:"ability-max;repeat:10;min:-2147483647;default:0" json:"ability-max" xml:"ability-max,attr"`
	OnceAttachAbilityMin         []int32 `bns:"once-attach-ability-min;repeat:10;min:-2147483647;default:0" json:"once-attach-ability-min" xml:"once-attach-ability-min,attr"`
	OnceAttachAbilityMax         []int32 `bns:"once-attach-ability-max;repeat:10;min:-2147483647;default:0" json:"once-attach-ability-max" xml:"once-attach-ability-max,attr"`
	AttachAbilityWeight          []int16 `bns:"attach-ability-weight;repeat:10;max:32768;default:0" json:"attach-ability-weight" xml:"attach-ability-weight,attr"`
	Warning                      ItemspiritWarning `bns:"warning;max:0;default:none" json:"warning" xml:"warning,attr"`
	UseRandomAbilityValueSelect  bool `bns:"use-random-ability-value-select;max:0;default:n" json:"use-random-ability-value-select" xml:"use-random-ability-value-select,attr"`
	SelectCount                  int32 `bns:"select-count;max:4;default:0" json:"select-count" xml:"select-count,attr"`
}

// 指定表名
func (Itemspirit) TableName() string {
	return "ItemspiritData.xml"
}

// 指定版本
func (Itemspirit) TableVersion() string {
	return "0.8"
}


// ItemspiritApplicablePart 枚举类型定义
type ItemspiritApplicablePart string

const (
	ItemspiritApplicablePart_NONE ItemspiritApplicablePart = "none"
	ItemspiritApplicablePart_WEAPON ItemspiritApplicablePart = "weapon"
	ItemspiritApplicablePart_COSTUME ItemspiritApplicablePart = "costume"
	ItemspiritApplicablePart_EARRING ItemspiritApplicablePart = "earring"
	ItemspiritApplicablePart_EYEGLASS ItemspiritApplicablePart = "eyeglass"
	ItemspiritApplicablePart_HAT ItemspiritApplicablePart = "hat"
	ItemspiritApplicablePart_RING ItemspiritApplicablePart = "ring"
	ItemspiritApplicablePart_NECKLACE ItemspiritApplicablePart = "necklace"
	ItemspiritApplicablePart_GEM_1 ItemspiritApplicablePart = "gem-1"
	ItemspiritApplicablePart_GEM_2 ItemspiritApplicablePart = "gem-2"
	ItemspiritApplicablePart_GEM_3 ItemspiritApplicablePart = "gem-3"
	ItemspiritApplicablePart_GEM_4 ItemspiritApplicablePart = "gem-4"
	ItemspiritApplicablePart_GEM_5 ItemspiritApplicablePart = "gem-5"
	ItemspiritApplicablePart_GEM_6 ItemspiritApplicablePart = "gem-6"
	ItemspiritApplicablePart_GEM_7 ItemspiritApplicablePart = "gem-7"
	ItemspiritApplicablePart_GEM_8 ItemspiritApplicablePart = "gem-8"
	ItemspiritApplicablePart_ATTACH ItemspiritApplicablePart = "attach"
	ItemspiritApplicablePart_BELT ItemspiritApplicablePart = "belt"
	ItemspiritApplicablePart_BRACELET ItemspiritApplicablePart = "bracelet"
	ItemspiritApplicablePart_SOUL ItemspiritApplicablePart = "soul"
	ItemspiritApplicablePart_SOUL_2 ItemspiritApplicablePart = "soul-2"
	ItemspiritApplicablePart_GLOVES ItemspiritApplicablePart = "gloves"
	ItemspiritApplicablePart_PET_1 ItemspiritApplicablePart = "pet-1"
	ItemspiritApplicablePart_PET_2 ItemspiritApplicablePart = "pet-2"
	ItemspiritApplicablePart_RUNE_1 ItemspiritApplicablePart = "rune-1"
	ItemspiritApplicablePart_RUNE_2 ItemspiritApplicablePart = "rune-2"
	ItemspiritApplicablePart_NOVA ItemspiritApplicablePart = "nova"
	ItemspiritApplicablePart_BADGE_1_PREMIUM ItemspiritApplicablePart = "badge-1-premium"
	ItemspiritApplicablePart_BADGE_2_PREMIUM ItemspiritApplicablePart = "badge-2-premium"
	ItemspiritApplicablePart_BADGE_3_PREMIUM ItemspiritApplicablePart = "badge-3-premium"
	ItemspiritApplicablePart_BADGE_1_NORMAL ItemspiritApplicablePart = "badge-1-normal"
	ItemspiritApplicablePart_BADGE_2_NORMAL ItemspiritApplicablePart = "badge-2-normal"
	ItemspiritApplicablePart_BADGE_3_NORMAL ItemspiritApplicablePart = "badge-3-normal"
	ItemspiritApplicablePart_BADGE_APPEARANCE ItemspiritApplicablePart = "badge-appearance"
	ItemspiritApplicablePart_VEHICLE ItemspiritApplicablePart = "vehicle"
	ItemspiritApplicablePart_NORMAL_STATE_APPEARANCE ItemspiritApplicablePart = "normal-state-appearance"
	ItemspiritApplicablePart_IDLE_STATE_APPEARANCE ItemspiritApplicablePart = "idle-state-appearance"
	ItemspiritApplicablePart_CHATTING_SYMBOL ItemspiritApplicablePart = "chatting-symbol"
	ItemspiritApplicablePart_PORTRAIT_APPEARANCE ItemspiritApplicablePart = "portrait-appearance"
	ItemspiritApplicablePart_HYPERMOVE_APPEARANCE ItemspiritApplicablePart = "hypermove-appearance"
	ItemspiritApplicablePart_NAME_PLATE_APPEARANCE ItemspiritApplicablePart = "name-plate-appearance"
	ItemspiritApplicablePart_SPEECH_BUBBLE_APPEARANCE ItemspiritApplicablePart = "speech-bubble-appearance"
	ItemspiritApplicablePart_TALK_SOCIAL ItemspiritApplicablePart = "talk-social"
	ItemspiritApplicablePart_ARMLET_1 ItemspiritApplicablePart = "armlet-1"
	ItemspiritApplicablePart_ARMLET_2 ItemspiritApplicablePart = "armlet-2"
)

func (t *ItemspiritApplicablePart) UnmarshalText(text []byte) error {
	*t = ItemspiritApplicablePart(string(text))
	return nil
}


// ItemspiritAttachAbility 枚举类型定义
type ItemspiritAttachAbility string

const (
	ItemspiritAttachAbility_NONE ItemspiritAttachAbility = "none"
	ItemspiritAttachAbility_ATTACK_POWER_EQUIP_MIN_AND_MAX ItemspiritAttachAbility = "attack-power-equip-min-and-max"
	ItemspiritAttachAbility_DEFEND_POWER_EQUIP_VALUE ItemspiritAttachAbility = "defend-power-equip-value"
	ItemspiritAttachAbility_DEFEND_RESIST_POWER_EQUIP_VALUE ItemspiritAttachAbility = "defend-resist-power-equip-value"
	ItemspiritAttachAbility_ATTACK_HIT_BASE_PERCENT ItemspiritAttachAbility = "attack-hit-base-percent"
	ItemspiritAttachAbility_ATTACK_HIT_VALUE ItemspiritAttachAbility = "attack-hit-value"
	ItemspiritAttachAbility_ATTACK_CRITICAL_BASE_PERCENT ItemspiritAttachAbility = "attack-critical-base-percent"
	ItemspiritAttachAbility_ATTACK_CRITICAL_VALUE ItemspiritAttachAbility = "attack-critical-value"
	ItemspiritAttachAbility_DEFEND_CRITICAL_BASE_PERCENT ItemspiritAttachAbility = "defend-critical-base-percent"
	ItemspiritAttachAbility_DEFEND_CRITICAL_VALUE ItemspiritAttachAbility = "defend-critical-value"
	ItemspiritAttachAbility_DEFEND_DODGE_BASE_PERCENT ItemspiritAttachAbility = "defend-dodge-base-percent"
	ItemspiritAttachAbility_DEFEND_DODGE_VALUE ItemspiritAttachAbility = "defend-dodge-value"
	ItemspiritAttachAbility_DEFEND_PARRY_BASE_PERCENT ItemspiritAttachAbility = "defend-parry-base-percent"
	ItemspiritAttachAbility_DEFEND_PARRY_VALUE ItemspiritAttachAbility = "defend-parry-value"
	ItemspiritAttachAbility_ATTACK_STIFF_DURATION_BASE_PERCENT ItemspiritAttachAbility = "attack-stiff-duration-base-percent"
	ItemspiritAttachAbility_ATTACK_STIFF_DURATION_VALUE ItemspiritAttachAbility = "attack-stiff-duration-value"
	ItemspiritAttachAbility_DEFEND_STIFF_DURATION_BASE_PERCENT ItemspiritAttachAbility = "defend-stiff-duration-base-percent"
	ItemspiritAttachAbility_DEFEND_STIFF_DURATION_VALUE ItemspiritAttachAbility = "defend-stiff-duration-value"
	ItemspiritAttachAbility_CAST_DURATION_BASE_PERCENT ItemspiritAttachAbility = "cast-duration-base-percent"
	ItemspiritAttachAbility_CAST_DURATION_VALUE ItemspiritAttachAbility = "cast-duration-value"
	ItemspiritAttachAbility_DEFEND_PHYSICAL_DAMAGE_REDUCE_PERCENT ItemspiritAttachAbility = "defend-physical-damage-reduce-percent"
	ItemspiritAttachAbility_DEFEND_FORCE_DAMAGE_REDUCE_PERCENT ItemspiritAttachAbility = "defend-force-damage-reduce-percent"
	ItemspiritAttachAbility_ATTACK_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attack-damage-modify-percent"
	ItemspiritAttachAbility_ATTACK_DAMAGE_MODIFY_DIFF ItemspiritAttachAbility = "attack-damage-modify-diff"
	ItemspiritAttachAbility_DEFEND_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "defend-damage-modify-percent"
	ItemspiritAttachAbility_DEFEND_DAMAGE_MODIFY_DIFF ItemspiritAttachAbility = "defend-damage-modify-diff"
	ItemspiritAttachAbility_MAX_HP ItemspiritAttachAbility = "max-hp"
	ItemspiritAttachAbility_HP_REGEN ItemspiritAttachAbility = "hp-regen"
	ItemspiritAttachAbility_HP_REGEN_COMBAT ItemspiritAttachAbility = "hp-regen-combat"
	ItemspiritAttachAbility_ATTACK_PIERCE_VALUE ItemspiritAttachAbility = "attack-pierce-value"
	ItemspiritAttachAbility_ATTACK_CONCENTRATE_VALUE ItemspiritAttachAbility = "attack-concentrate-value"
	ItemspiritAttachAbility_DEFEND_PERFECT_PARRY_REDUCE_PERCENT ItemspiritAttachAbility = "defend-perfect-parry-reduce-percent"
	ItemspiritAttachAbility_DEFEND_COUNTER_REDUCE_PERCENT ItemspiritAttachAbility = "defend-counter-reduce-percent"
	ItemspiritAttachAbility_ATTACK_CRITICAL_DAMAGE_PERCENT ItemspiritAttachAbility = "attack-critical-damage-percent"
	ItemspiritAttachAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_EQUIP_MIN_AND_MAX ItemspiritAttachAbility = "pve-boss-level-npc-attack-power-equip-min-and-max"
	ItemspiritAttachAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_EQUIP_VALUE ItemspiritAttachAbility = "pve-boss-level-npc-defend-power-equip-value"
	ItemspiritAttachAbility_PVP_ATTACK_POWER_EQUIP_MIN_AND_MAX ItemspiritAttachAbility = "pvp-attack-power-equip-min-and-max"
	ItemspiritAttachAbility_PVP_DEFEND_POWER_EQUIP_VALUE ItemspiritAttachAbility = "pvp-defend-power-equip-value"
	ItemspiritAttachAbility_ATTACK_CRITICAL_DAMAGE_VALUE ItemspiritAttachAbility = "attack-critical-damage-value"
	ItemspiritAttachAbility_MAX_GUARD_GAUGE ItemspiritAttachAbility = "max-guard-gauge"
	ItemspiritAttachAbility_ATTACK_ATTRIBUTE_VALUE ItemspiritAttachAbility = "attack-attribute-value"
	ItemspiritAttachAbility_R_ATTACK_STIFF_DURATION_EQUIP_VALUE ItemspiritAttachAbility = "r-attack-stiff-duration-equip-value"
	ItemspiritAttachAbility_R_DEFEND_STIFF_DURATION_EQUIP_VALUE ItemspiritAttachAbility = "r-defend-stiff-duration-equip-value"
	ItemspiritAttachAbility_R_AOE_DEFEND_POWER_VALUE_EQUIP ItemspiritAttachAbility = "r-aoe-defend-power-value-equip"
	ItemspiritAttachAbility_R_HEAL_POWER_EQUIP_VALUE ItemspiritAttachAbility = "r-heal-power-equip-value"
	ItemspiritAttachAbility_R_DEFEND_STRENGTH_EQUIP_VALUE ItemspiritAttachAbility = "r-defend-strength-equip-value"
	ItemspiritAttachAbility_R_ATTACK_PRECISE_EQUIP_VALUE ItemspiritAttachAbility = "r-attack-precise-equip-value"
	ItemspiritAttachAbility_R_ATTACK_AOE_PIERCE_VALUE_EQUIP ItemspiritAttachAbility = "r-attack-aoe-pierce-value-equip"
	ItemspiritAttachAbility_R_ATTACK_ABNORMAL_HIT_EQUIP_VALUE ItemspiritAttachAbility = "r-attack-abnormal-hit-equip-value"
	ItemspiritAttachAbility_R_DEFEND_ABNORMAL_DODGE_EQUIP_VALUE ItemspiritAttachAbility = "r-defend-abnormal-dodge-equip-value"
	ItemspiritAttachAbility_R_SUPPORT_POWER_EQUIP_VALUE ItemspiritAttachAbility = "r-support-power-equip-value"
	ItemspiritAttachAbility_R_HYPERMOVE_POWER_EQUIP_VALUE ItemspiritAttachAbility = "r-hypermove-power-equip-value"
	ItemspiritAttachAbility_ATTACK_ATTRIBUTE_BASE_PERCENT ItemspiritAttachAbility = "attack-attribute-base-percent"
	ItemspiritAttachAbility_DEFEND_DIFFICULTY_TYPE_DAMAGE_REDUCE_PERCENT ItemspiritAttachAbility = "defend-difficulty-type-damage-reduce-percent"
	ItemspiritAttachAbility_ATTACK_ATTRIBUTE_VALUE_EQUIP ItemspiritAttachAbility = "attack-attribute-value-equip"
	ItemspiritAttachAbility_ABNORMAL_ATTACK_POWER_VALUE_EQUIP ItemspiritAttachAbility = "abnormal-attack-power-value-equip"
	ItemspiritAttachAbility_ABNORMAL_DEFEND_POWER_VALUE ItemspiritAttachAbility = "abnormal-defend-power-value"
	ItemspiritAttachAbility_HEAL_POWER_VALUE ItemspiritAttachAbility = "heal-power-value"
	ItemspiritAttachAbility_ATTACK_CRITICAL_DAMAGE_VALUE_EQUIP ItemspiritAttachAbility = "attack-critical-damage-value-equip"
	ItemspiritAttachAbility_ATTACK_PIERCE_BASE_PERCENT ItemspiritAttachAbility = "attack-pierce-base-percent"
	ItemspiritAttachAbility_ABNORMAL_ATTACK_BASE_PERCENT ItemspiritAttachAbility = "abnormal-attack-base-percent"
	ItemspiritAttachAbility_ABNORMAL_ATTACK_POWER_VALUE ItemspiritAttachAbility = "abnormal-attack-power-value"
	ItemspiritAttachAbility_ABNORMAL_DEFEND_BASE_PERCENT ItemspiritAttachAbility = "abnormal-defend-base-percent"
	ItemspiritAttachAbility_HEAL_POWER_BASE_PERCENT ItemspiritAttachAbility = "heal-power-base-percent"
	ItemspiritAttachAbility_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "race-type-1-attack-damage-modify-percent"
	ItemspiritAttachAbility_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "race-type-2-attack-damage-modify-percent"
	ItemspiritAttachAbility_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "race-type-3-attack-damage-modify-percent"
	ItemspiritAttachAbility_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "race-type-4-attack-damage-modify-percent"
	ItemspiritAttachAbility_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "race-type-5-attack-damage-modify-percent"
	ItemspiritAttachAbility_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "race-type-6-attack-damage-modify-percent"
	ItemspiritAttachAbility_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "race-type-7-attack-damage-modify-percent"
	ItemspiritAttachAbility_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "race-type-1-defend-damage-modify-percent"
	ItemspiritAttachAbility_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "race-type-2-defend-damage-modify-percent"
	ItemspiritAttachAbility_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "race-type-3-defend-damage-modify-percent"
	ItemspiritAttachAbility_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "race-type-4-defend-damage-modify-percent"
	ItemspiritAttachAbility_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "race-type-5-defend-damage-modify-percent"
	ItemspiritAttachAbility_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "race-type-6-defend-damage-modify-percent"
	ItemspiritAttachAbility_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "race-type-7-defend-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-1-attack-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-2-attack-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-3-attack-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-4-attack-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-5-attack-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-6-attack-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-7-attack-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-8-attack-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-9-attack-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-10-attack-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-11-attack-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-12-attack-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-1-defend-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-2-defend-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-3-defend-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-4-defend-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-5-defend-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-6-defend-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-7-defend-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-8-defend-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-9-defend-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-10-defend-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-11-defend-damage-modify-percent"
	ItemspiritAttachAbility_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT ItemspiritAttachAbility = "attribute-type-12-defend-damage-modify-percent"
	ItemspiritAttachAbility_DEFEND_CRITICAL_DAMAGE_VALUE ItemspiritAttachAbility = "defend-critical-damage-value"
	ItemspiritAttachAbility_DEFEND_CRITICAL_DAMAGE_VALUE_EQUIP ItemspiritAttachAbility = "defend-critical-damage-value-equip"
	ItemspiritAttachAbility_ATTACK_PARRY_PIERCE_PERCENT ItemspiritAttachAbility = "attack-parry-pierce-percent"
	ItemspiritAttachAbility_DEFEND_CRITICAL_DAMAGE_PERCENT ItemspiritAttachAbility = "defend-critical-damage-percent"
	ItemspiritAttachAbility_JOB_ABILITY_1 ItemspiritAttachAbility = "job-ability-1"
	ItemspiritAttachAbility_JOB_ABILITY_2 ItemspiritAttachAbility = "job-ability-2"
	ItemspiritAttachAbility_HEAL_POWER_DIFF ItemspiritAttachAbility = "heal-power-diff"
	ItemspiritAttachAbility_AOE_DEFEND_BASE_PERCENT ItemspiritAttachAbility = "aoe-defend-base-percent"
	ItemspiritAttachAbility_AOE_DEFEND_POWER_VALUE ItemspiritAttachAbility = "aoe-defend-power-value"
	ItemspiritAttachAbility_HATE_POWER_EQUIP_VALUE ItemspiritAttachAbility = "hate-power-equip-value"
	ItemspiritAttachAbility_ADDITIONAL_EXP_DIFF_BY_KILL ItemspiritAttachAbility = "additional-exp-diff-by-kill"
	ItemspiritAttachAbility_ADDITIONAL_EXP_PERCENT_BY_KILL ItemspiritAttachAbility = "additional-exp-percent-by-kill"
	ItemspiritAttachAbility_ATTACK_ABNORMAL_HIT_EQUIP_VALUE ItemspiritAttachAbility = "attack-abnormal-hit-equip-value"
	ItemspiritAttachAbility_DEFEND_ABNORMAL_RESISTANCE_EQUIP_VALUE ItemspiritAttachAbility = "defend-abnormal-resistance-equip-value"
)

func (t *ItemspiritAttachAbility) UnmarshalText(text []byte) error {
	*t = ItemspiritAttachAbility(string(text))
	return nil
}


// ItemspiritWarning 枚举类型定义
type ItemspiritWarning string

const (
	ItemspiritWarning_NONE ItemspiritWarning = "none"
	ItemspiritWarning_FAIL ItemspiritWarning = "fail"
)

func (t *ItemspiritWarning) UnmarshalText(text []byte) error {
	*t = ItemspiritWarning(string(text))
	return nil
}

