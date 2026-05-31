package game

import (
	"bnszs-data/models"
)

// CraftCaseRecipe 模型
type CraftCaseRecipe struct {
	models.Record
	Id                            int32 `bns:"id;key:true;required:true;min:-2147483647" json:"id" xml:"id,attr"`
	Alias                         string `bns:"alias;required:true;max:50" json:"alias" xml:"alias,attr"`
	Publisher                     CraftCaseRecipePublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	GroupAlias                    string `bns:"group-alias;max:0" json:"group-alias" xml:"group-alias,attr"`
	CaseOption                    int8 `bns:"case-option;required:true;max:5;default:1" json:"case-option" xml:"case-option,attr"`
	CraftDuration                 int32 `bns:"craft-duration;default:0" json:"craft-duration" xml:"craft-duration,attr"`
	UseState                      CraftCaseRecipeUseState `bns:"use-state;max:0;default:in-use" json:"use-state" xml:"use-state,attr"`
	Name                          string `bns:"name;required:true;max:0" json:"name" xml:"name,attr"`
	Desc                          string `bns:"desc;max:0" json:"desc" xml:"desc,attr"`
	RequirementName               string `bns:"requirement-name;max:0" json:"requirement-name" xml:"requirement-name,attr"`
	LocationDesc                  string `bns:"location-desc;max:0" json:"location-desc" xml:"location-desc,attr"`
	RequiredCraftExp              int16 `bns:"required-craft-exp;max:32767;default:0" json:"required-craft-exp" xml:"required-craft-exp,attr"`
	RequiredAchievementId         int32 `bns:"required-achievement-id;min:-2147483647;default:0" json:"required-achievement-id" xml:"required-achievement-id,attr"`
	RequiredAchievementStepMin    int16 `bns:"required-achievement-step-min;min:-32768;max:32767;default:0" json:"required-achievement-step-min" xml:"required-achievement-step-min,attr"`
	CostMoney                     int32 `bns:"cost-money;default:0" json:"cost-money" xml:"cost-money,attr"`
	CostMaterial                  []string `bns:"cost-material;repeat:8;max:0" json:"cost-material" xml:"cost-material,attr"`
	CostMaterialConditionType     CraftCaseRecipeCostMaterialConditionType `bns:"cost-material-condition-type;repeat:8;max:0;default:all" json:"cost-material-condition-type" xml:"cost-material-condition-type,attr"`
	CostMaterialAmount            []int16 `bns:"cost-material-amount;repeat:8;min:-32768;max:32767;default:0" json:"cost-material-amount" xml:"cost-material-amount,attr"`
	RewardCraftExp                int16 `bns:"reward-craft-exp;max:32767;default:0" json:"reward-craft-exp" xml:"reward-craft-exp,attr"`
	HalfCraftExpStep              int16 `bns:"half-craft-exp-step;max:32767;default:0" json:"half-craft-exp-step" xml:"half-craft-exp-step,attr"`
	ZeroCraftExpStep              int16 `bns:"zero-craft-exp-step;max:32767;default:0" json:"zero-craft-exp-step" xml:"zero-craft-exp-step,attr"`
	RewardCraftBonusExp           int16 `bns:"reward-craft-bonus-exp;max:32767;default:0" json:"reward-craft-bonus-exp" xml:"reward-craft-bonus-exp,attr"`
	HalfCraftBonusExpStep         int16 `bns:"half-craft-bonus-exp-step;max:32767;default:0" json:"half-craft-bonus-exp-step" xml:"half-craft-bonus-exp-step,attr"`
	ZeroCraftBonusExpStep         int16 `bns:"zero-craft-bonus-exp-step;max:32767;default:0" json:"zero-craft-bonus-exp-step" xml:"zero-craft-bonus-exp-step,attr"`
	RewardItem                    []string `bns:"reward-item;repeat:5;max:0" json:"reward-item" xml:"reward-item,attr"`
	RewardItemMin                 []int32 `bns:"reward-item-min;repeat:5;default:0" json:"reward-item-min" xml:"reward-item-min,attr"`
	RewardItemMax                 []int32 `bns:"reward-item-max;repeat:5;default:0" json:"reward-item-max" xml:"reward-item-max,attr"`
	RewardItemReference           []int32 `bns:"reward-item-reference;repeat:5;default:0" json:"reward-item-reference" xml:"reward-item-reference,attr"`
	RewardItemRandomDistribution  []string `bns:"reward-item-random-distribution;repeat:5;max:0" json:"reward-item-random-distribution" xml:"reward-item-random-distribution,attr"`
}

// 指定表名
func (CraftCaseRecipe) TableName() string {
	return "CraftCaseRecipeData.xml"
}

// 指定版本
func (CraftCaseRecipe) TableVersion() string {
	return "1.0"
}


// CraftCaseRecipePublisher 枚举类型定义
type CraftCaseRecipePublisher string

const (
	CraftCaseRecipePublisher_NONE CraftCaseRecipePublisher = "NONE"
	CraftCaseRecipePublisher_NCK CraftCaseRecipePublisher = "NCK"
	CraftCaseRecipePublisher_NCA CraftCaseRecipePublisher = "NCA"
	CraftCaseRecipePublisher_NCJ CraftCaseRecipePublisher = "NCJ"
	CraftCaseRecipePublisher_NCT CraftCaseRecipePublisher = "NCT"
	CraftCaseRecipePublisher_INV CraftCaseRecipePublisher = "INV"
	CraftCaseRecipePublisher_TX CraftCaseRecipePublisher = "TX"
	CraftCaseRecipePublisher_NCK_NEO_GOLD CraftCaseRecipePublisher = "NCK_NEO_GOLD"
)

func (t *CraftCaseRecipePublisher) UnmarshalText(text []byte) error {
	*t = CraftCaseRecipePublisher(string(text))
	return nil
}


// CraftCaseRecipeUseState 枚举类型定义
type CraftCaseRecipeUseState string

const (
	CraftCaseRecipeUseState_INVALID_STATE CraftCaseRecipeUseState = "invalid-state"
	CraftCaseRecipeUseState_NO_MORE_USE CraftCaseRecipeUseState = "no-more-use"
	CraftCaseRecipeUseState_IN_USE CraftCaseRecipeUseState = "in-use"
)

func (t *CraftCaseRecipeUseState) UnmarshalText(text []byte) error {
	*t = CraftCaseRecipeUseState(string(text))
	return nil
}


// CraftCaseRecipeCostMaterialConditionType 枚举类型定义
type CraftCaseRecipeCostMaterialConditionType string

const (
	CraftCaseRecipeCostMaterialConditionType_NONE CraftCaseRecipeCostMaterialConditionType = "none"
	CraftCaseRecipeCostMaterialConditionType_ALL CraftCaseRecipeCostMaterialConditionType = "all"
	CraftCaseRecipeCostMaterialConditionType_WEAPON CraftCaseRecipeCostMaterialConditionType = "weapon"
	CraftCaseRecipeCostMaterialConditionType_SWORD CraftCaseRecipeCostMaterialConditionType = "sword"
	CraftCaseRecipeCostMaterialConditionType_BLADE_MASTER_SWORD CraftCaseRecipeCostMaterialConditionType = "blade-master-sword"
	CraftCaseRecipeCostMaterialConditionType_LYN_SWORD CraftCaseRecipeCostMaterialConditionType = "lyn-sword"
	CraftCaseRecipeCostMaterialConditionType_GAUNTLET CraftCaseRecipeCostMaterialConditionType = "gauntlet"
	CraftCaseRecipeCostMaterialConditionType_STAFF CraftCaseRecipeCostMaterialConditionType = "staff"
	CraftCaseRecipeCostMaterialConditionType_AURA_BANGLE CraftCaseRecipeCostMaterialConditionType = "aura-bangle"
	CraftCaseRecipeCostMaterialConditionType_DAGGER CraftCaseRecipeCostMaterialConditionType = "dagger"
	CraftCaseRecipeCostMaterialConditionType_AXE CraftCaseRecipeCostMaterialConditionType = "axe"
	CraftCaseRecipeCostMaterialConditionType_ACCESSORY CraftCaseRecipeCostMaterialConditionType = "accessory"
	CraftCaseRecipeCostMaterialConditionType_RING CraftCaseRecipeCostMaterialConditionType = "ring"
	CraftCaseRecipeCostMaterialConditionType_EARRING CraftCaseRecipeCostMaterialConditionType = "earring"
	CraftCaseRecipeCostMaterialConditionType_NECKLACE CraftCaseRecipeCostMaterialConditionType = "necklace"
	CraftCaseRecipeCostMaterialConditionType_BELT CraftCaseRecipeCostMaterialConditionType = "belt"
	CraftCaseRecipeCostMaterialConditionType_BRACELET CraftCaseRecipeCostMaterialConditionType = "bracelet"
	CraftCaseRecipeCostMaterialConditionType_SOUL CraftCaseRecipeCostMaterialConditionType = "soul"
	CraftCaseRecipeCostMaterialConditionType_ASSASSIN_DAGGER CraftCaseRecipeCostMaterialConditionType = "assassin-dagger"
	CraftCaseRecipeCostMaterialConditionType_WARLOCK_DAGGER CraftCaseRecipeCostMaterialConditionType = "warlock-dagger"
	CraftCaseRecipeCostMaterialConditionType_GEM_1 CraftCaseRecipeCostMaterialConditionType = "gem-1"
	CraftCaseRecipeCostMaterialConditionType_GEM_2 CraftCaseRecipeCostMaterialConditionType = "gem-2"
	CraftCaseRecipeCostMaterialConditionType_GEM_3 CraftCaseRecipeCostMaterialConditionType = "gem-3"
	CraftCaseRecipeCostMaterialConditionType_GEM_4 CraftCaseRecipeCostMaterialConditionType = "gem-4"
	CraftCaseRecipeCostMaterialConditionType_GEM_5 CraftCaseRecipeCostMaterialConditionType = "gem-5"
	CraftCaseRecipeCostMaterialConditionType_GEM_6 CraftCaseRecipeCostMaterialConditionType = "gem-6"
	CraftCaseRecipeCostMaterialConditionType_GEM_7 CraftCaseRecipeCostMaterialConditionType = "gem-7"
	CraftCaseRecipeCostMaterialConditionType_GEM_8 CraftCaseRecipeCostMaterialConditionType = "gem-8"
	CraftCaseRecipeCostMaterialConditionType_SOUL_2 CraftCaseRecipeCostMaterialConditionType = "soul-2"
	CraftCaseRecipeCostMaterialConditionType_GLOVES CraftCaseRecipeCostMaterialConditionType = "gloves"
	CraftCaseRecipeCostMaterialConditionType_PET_1 CraftCaseRecipeCostMaterialConditionType = "pet-1"
	CraftCaseRecipeCostMaterialConditionType_PET_2 CraftCaseRecipeCostMaterialConditionType = "pet-2"
	CraftCaseRecipeCostMaterialConditionType_KUNG_FU_FIGHTER_GAUNTLET CraftCaseRecipeCostMaterialConditionType = "kung-fu-fighter-gauntlet"
	CraftCaseRecipeCostMaterialConditionType_SOUL_FIGHTER_GAUNTLET CraftCaseRecipeCostMaterialConditionType = "soul-fighter-gauntlet"
	CraftCaseRecipeCostMaterialConditionType_SHOOTER_GUN CraftCaseRecipeCostMaterialConditionType = "shooter-gun"
	CraftCaseRecipeCostMaterialConditionType_RUNE_1 CraftCaseRecipeCostMaterialConditionType = "rune-1"
	CraftCaseRecipeCostMaterialConditionType_RUNE_2 CraftCaseRecipeCostMaterialConditionType = "rune-2"
	CraftCaseRecipeCostMaterialConditionType_WEAPON_ENCHANT_GEM CraftCaseRecipeCostMaterialConditionType = "weapon-enchant-gem"
	CraftCaseRecipeCostMaterialConditionType_WEAPON_ENCHANT_GEM_1 CraftCaseRecipeCostMaterialConditionType = "weapon-enchant-gem-1"
	CraftCaseRecipeCostMaterialConditionType_WEAPON_ENCHANT_GEM_2 CraftCaseRecipeCostMaterialConditionType = "weapon-enchant-gem-2"
	CraftCaseRecipeCostMaterialConditionType_GREAT_SWORD CraftCaseRecipeCostMaterialConditionType = "great-sword"
	CraftCaseRecipeCostMaterialConditionType_LONG_BOW CraftCaseRecipeCostMaterialConditionType = "long-bow"
	CraftCaseRecipeCostMaterialConditionType_SPEAR CraftCaseRecipeCostMaterialConditionType = "spear"
	CraftCaseRecipeCostMaterialConditionType_ORB CraftCaseRecipeCostMaterialConditionType = "orb"
	CraftCaseRecipeCostMaterialConditionType_DUAL_BLADE CraftCaseRecipeCostMaterialConditionType = "dual-blade"
	CraftCaseRecipeCostMaterialConditionType_NOVA CraftCaseRecipeCostMaterialConditionType = "nova"
	CraftCaseRecipeCostMaterialConditionType_BADGE_1 CraftCaseRecipeCostMaterialConditionType = "badge-1"
	CraftCaseRecipeCostMaterialConditionType_BADGE_2 CraftCaseRecipeCostMaterialConditionType = "badge-2"
	CraftCaseRecipeCostMaterialConditionType_BADGE_3 CraftCaseRecipeCostMaterialConditionType = "badge-3"
	CraftCaseRecipeCostMaterialConditionType_BADGE_APPEARANCE CraftCaseRecipeCostMaterialConditionType = "badge-appearance"
	CraftCaseRecipeCostMaterialConditionType_ACCESSORY_ENCHANT_GEM CraftCaseRecipeCostMaterialConditionType = "accessory-enchant-gem"
	CraftCaseRecipeCostMaterialConditionType_RING_ENCHANT_GEM_1 CraftCaseRecipeCostMaterialConditionType = "ring-enchant-gem-1"
	CraftCaseRecipeCostMaterialConditionType_RING_ENCHANT_GEM_2 CraftCaseRecipeCostMaterialConditionType = "ring-enchant-gem-2"
	CraftCaseRecipeCostMaterialConditionType_RING_ENCHANT_GEM_3 CraftCaseRecipeCostMaterialConditionType = "ring-enchant-gem-3"
	CraftCaseRecipeCostMaterialConditionType_EARRING_ENCHANT_GEM_1 CraftCaseRecipeCostMaterialConditionType = "earring-enchant-gem-1"
	CraftCaseRecipeCostMaterialConditionType_EARRING_ENCHANT_GEM_2 CraftCaseRecipeCostMaterialConditionType = "earring-enchant-gem-2"
	CraftCaseRecipeCostMaterialConditionType_EARRING_ENCHANT_GEM_3 CraftCaseRecipeCostMaterialConditionType = "earring-enchant-gem-3"
	CraftCaseRecipeCostMaterialConditionType_NECKLACE_ENCHANT_GEM_1 CraftCaseRecipeCostMaterialConditionType = "necklace-enchant-gem-1"
	CraftCaseRecipeCostMaterialConditionType_NECKLACE_ENCHANT_GEM_2 CraftCaseRecipeCostMaterialConditionType = "necklace-enchant-gem-2"
	CraftCaseRecipeCostMaterialConditionType_NECKLACE_ENCHANT_GEM_3 CraftCaseRecipeCostMaterialConditionType = "necklace-enchant-gem-3"
	CraftCaseRecipeCostMaterialConditionType_BELT_ENCHANT_GEM_1 CraftCaseRecipeCostMaterialConditionType = "belt-enchant-gem-1"
	CraftCaseRecipeCostMaterialConditionType_BELT_ENCHANT_GEM_2 CraftCaseRecipeCostMaterialConditionType = "belt-enchant-gem-2"
	CraftCaseRecipeCostMaterialConditionType_BELT_ENCHANT_GEM_3 CraftCaseRecipeCostMaterialConditionType = "belt-enchant-gem-3"
	CraftCaseRecipeCostMaterialConditionType_BRACELET_ENCHANT_GEM_1 CraftCaseRecipeCostMaterialConditionType = "bracelet-enchant-gem-1"
	CraftCaseRecipeCostMaterialConditionType_BRACELET_ENCHANT_GEM_2 CraftCaseRecipeCostMaterialConditionType = "bracelet-enchant-gem-2"
	CraftCaseRecipeCostMaterialConditionType_BRACELET_ENCHANT_GEM_3 CraftCaseRecipeCostMaterialConditionType = "bracelet-enchant-gem-3"
	CraftCaseRecipeCostMaterialConditionType_GLOVES_ENCHANT_GEM_1 CraftCaseRecipeCostMaterialConditionType = "gloves-enchant-gem-1"
	CraftCaseRecipeCostMaterialConditionType_GLOVES_ENCHANT_GEM_2 CraftCaseRecipeCostMaterialConditionType = "gloves-enchant-gem-2"
	CraftCaseRecipeCostMaterialConditionType_GLOVES_ENCHANT_GEM_3 CraftCaseRecipeCostMaterialConditionType = "gloves-enchant-gem-3"
	CraftCaseRecipeCostMaterialConditionType_INSTRUMENT CraftCaseRecipeCostMaterialConditionType = "instrument"
	CraftCaseRecipeCostMaterialConditionType_ARMLET_1 CraftCaseRecipeCostMaterialConditionType = "armlet-1"
	CraftCaseRecipeCostMaterialConditionType_ARMLET_2 CraftCaseRecipeCostMaterialConditionType = "armlet-2"
)

func (t *CraftCaseRecipeCostMaterialConditionType) UnmarshalText(text []byte) error {
	*t = CraftCaseRecipeCostMaterialConditionType(string(text))
	return nil
}

