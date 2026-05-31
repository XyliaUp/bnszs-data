package game

import (
	"bnszs-data/models"
)

// CraftRecipe 模型
type CraftRecipe struct {
	models.Record
	Id                          int64 `bns:"id;key:true;required:true;min:-9223372036854775807;max:9223372036854775807" json:"id" xml:"id,attr"`
	Alias                       string `bns:"alias;required:true;max:50" json:"alias" xml:"alias,attr"`
	Name                        string `bns:"name;required:true;max:0" json:"name" xml:"name,attr"`
	Desc                        string `bns:"desc;max:0" json:"desc" xml:"desc,attr"`
	RequirementName             string `bns:"requirement-name;max:0" json:"requirement-name" xml:"requirement-name,attr"`
	LocationDesc                string `bns:"location-desc;max:0" json:"location-desc" xml:"location-desc,attr"`
	Category                    CraftRecipeCategory `bns:"category;required:true;max:0" json:"category" xml:"category,attr"`
	InnerCategory               int32 `bns:"inner-category;required:true;min:-2147483647" json:"inner-category" xml:"inner-category,attr"`
	MoneyCost                   int32 `bns:"money-cost;default:0" json:"money-cost" xml:"money-cost,attr"`
	Material                    []string `bns:"material;repeat:5;max:0;default:0" json:"material" xml:"material,attr"`
	MaterialAmount              []int16 `bns:"material-amount;repeat:5;min:-32768;max:32767;default:0" json:"material-amount" xml:"material-amount,attr"`
	BrandMaterial               []string `bns:"brand-material;repeat:5;max:0" json:"brand-material" xml:"brand-material,attr"`
	BrandMaterialConditionType  CraftRecipeBrandMaterialConditionType `bns:"brand-material-condition-type;repeat:5;max:0;default:all" json:"brand-material-condition-type" xml:"brand-material-condition-type,attr"`
	BrandMaterialAmount         []int16 `bns:"brand-material-amount;repeat:5;min:-32768;max:32767;default:0" json:"brand-material-amount" xml:"brand-material-amount,attr"`
	LimitProductionExp          int16 `bns:"limit-production-exp;max:32767;default:0" json:"limit-production-exp" xml:"limit-production-exp,attr"`
	CompleteQuest               string `bns:"complete-quest;max:0" json:"complete-quest" xml:"complete-quest,attr"`
	RewardProductionExp         int16 `bns:"reward-production-exp;max:32767;default:0" json:"reward-production-exp" xml:"reward-production-exp,attr"`
	RewardProductionExpBonus    int16 `bns:"reward-production-exp-bonus;max:32767;default:0" json:"reward-production-exp-bonus" xml:"reward-production-exp-bonus,attr"`
	HalfProductionExpStep       int16 `bns:"half-production-exp-step;max:32767;default:0" json:"half-production-exp-step" xml:"half-production-exp-step,attr"`
	ZeroProductionExpStep       int16 `bns:"zero-production-exp-step;max:32767;default:0" json:"zero-production-exp-step" xml:"zero-production-exp-step,attr"`
	Customizable                bool `bns:"customizable;max:0;default:n" json:"customizable" xml:"customizable,attr"`
	DeliveryMethod              CraftRecipeDeliveryMethod `bns:"delivery-method;max:0;default:free" json:"delivery-method" xml:"delivery-method,attr"`
	Step                        []string `bns:"step;repeat:4;max:0" json:"step" xml:"step,attr"`
	RecipeType                  CraftRecipeRecipeType `bns:"recipe-type;max:0;default:normal" json:"recipe-type" xml:"recipe-type,attr"`
	UseState                    CraftRecipeUseState `bns:"use-state;max:0;default:in-use" json:"use-state" xml:"use-state,attr"`
}

// 指定表名
func (CraftRecipe) TableName() string {
	return "CraftRecipeData.xml"
}

// 指定版本
func (CraftRecipe) TableVersion() string {
	return "0.12"
}


// CraftRecipeCategory 枚举类型定义
type CraftRecipeCategory string

const (
	CraftRecipeCategory_NONE CraftRecipeCategory = "none"
	CraftRecipeCategory_PRODUCTION_TYPE_1 CraftRecipeCategory = "production-type-1"
	CraftRecipeCategory_PRODUCTION_TYPE_2 CraftRecipeCategory = "production-type-2"
	CraftRecipeCategory_PRODUCTION_TYPE_3 CraftRecipeCategory = "production-type-3"
	CraftRecipeCategory_PRODUCTION_TYPE_4 CraftRecipeCategory = "production-type-4"
	CraftRecipeCategory_PRODUCTION_TYPE_5 CraftRecipeCategory = "production-type-5"
	CraftRecipeCategory_PRODUCTION_TYPE_6 CraftRecipeCategory = "production-type-6"
	CraftRecipeCategory_PRODUCTION_TYPE_7 CraftRecipeCategory = "production-type-7"
	CraftRecipeCategory_GATHERING_TYPE_1 CraftRecipeCategory = "gathering-type-1"
	CraftRecipeCategory_GATHERING_TYPE_2 CraftRecipeCategory = "gathering-type-2"
	CraftRecipeCategory_GATHERING_TYPE_3 CraftRecipeCategory = "gathering-type-3"
	CraftRecipeCategory_GATHERING_TYPE_4 CraftRecipeCategory = "gathering-type-4"
	CraftRecipeCategory_GATHERING_TYPE_5 CraftRecipeCategory = "gathering-type-5"
	CraftRecipeCategory_GATHERING_TYPE_6 CraftRecipeCategory = "gathering-type-6"
	CraftRecipeCategory_GATHERING_TYPE_7 CraftRecipeCategory = "gathering-type-7"
)

func (t *CraftRecipeCategory) UnmarshalText(text []byte) error {
	*t = CraftRecipeCategory(string(text))
	return nil
}


// CraftRecipeBrandMaterialConditionType 枚举类型定义
type CraftRecipeBrandMaterialConditionType string

const (
	CraftRecipeBrandMaterialConditionType_NONE CraftRecipeBrandMaterialConditionType = "none"
	CraftRecipeBrandMaterialConditionType_ALL CraftRecipeBrandMaterialConditionType = "all"
	CraftRecipeBrandMaterialConditionType_WEAPON CraftRecipeBrandMaterialConditionType = "weapon"
	CraftRecipeBrandMaterialConditionType_SWORD CraftRecipeBrandMaterialConditionType = "sword"
	CraftRecipeBrandMaterialConditionType_BLADE_MASTER_SWORD CraftRecipeBrandMaterialConditionType = "blade-master-sword"
	CraftRecipeBrandMaterialConditionType_LYN_SWORD CraftRecipeBrandMaterialConditionType = "lyn-sword"
	CraftRecipeBrandMaterialConditionType_GAUNTLET CraftRecipeBrandMaterialConditionType = "gauntlet"
	CraftRecipeBrandMaterialConditionType_STAFF CraftRecipeBrandMaterialConditionType = "staff"
	CraftRecipeBrandMaterialConditionType_AURA_BANGLE CraftRecipeBrandMaterialConditionType = "aura-bangle"
	CraftRecipeBrandMaterialConditionType_DAGGER CraftRecipeBrandMaterialConditionType = "dagger"
	CraftRecipeBrandMaterialConditionType_AXE CraftRecipeBrandMaterialConditionType = "axe"
	CraftRecipeBrandMaterialConditionType_ACCESSORY CraftRecipeBrandMaterialConditionType = "accessory"
	CraftRecipeBrandMaterialConditionType_RING CraftRecipeBrandMaterialConditionType = "ring"
	CraftRecipeBrandMaterialConditionType_EARRING CraftRecipeBrandMaterialConditionType = "earring"
	CraftRecipeBrandMaterialConditionType_NECKLACE CraftRecipeBrandMaterialConditionType = "necklace"
	CraftRecipeBrandMaterialConditionType_BELT CraftRecipeBrandMaterialConditionType = "belt"
	CraftRecipeBrandMaterialConditionType_BRACELET CraftRecipeBrandMaterialConditionType = "bracelet"
	CraftRecipeBrandMaterialConditionType_SOUL CraftRecipeBrandMaterialConditionType = "soul"
	CraftRecipeBrandMaterialConditionType_ASSASSIN_DAGGER CraftRecipeBrandMaterialConditionType = "assassin-dagger"
	CraftRecipeBrandMaterialConditionType_WARLOCK_DAGGER CraftRecipeBrandMaterialConditionType = "warlock-dagger"
	CraftRecipeBrandMaterialConditionType_GEM_1 CraftRecipeBrandMaterialConditionType = "gem-1"
	CraftRecipeBrandMaterialConditionType_GEM_2 CraftRecipeBrandMaterialConditionType = "gem-2"
	CraftRecipeBrandMaterialConditionType_GEM_3 CraftRecipeBrandMaterialConditionType = "gem-3"
	CraftRecipeBrandMaterialConditionType_GEM_4 CraftRecipeBrandMaterialConditionType = "gem-4"
	CraftRecipeBrandMaterialConditionType_GEM_5 CraftRecipeBrandMaterialConditionType = "gem-5"
	CraftRecipeBrandMaterialConditionType_GEM_6 CraftRecipeBrandMaterialConditionType = "gem-6"
	CraftRecipeBrandMaterialConditionType_GEM_7 CraftRecipeBrandMaterialConditionType = "gem-7"
	CraftRecipeBrandMaterialConditionType_GEM_8 CraftRecipeBrandMaterialConditionType = "gem-8"
	CraftRecipeBrandMaterialConditionType_SOUL_2 CraftRecipeBrandMaterialConditionType = "soul-2"
	CraftRecipeBrandMaterialConditionType_GLOVES CraftRecipeBrandMaterialConditionType = "gloves"
	CraftRecipeBrandMaterialConditionType_PET_1 CraftRecipeBrandMaterialConditionType = "pet-1"
	CraftRecipeBrandMaterialConditionType_PET_2 CraftRecipeBrandMaterialConditionType = "pet-2"
	CraftRecipeBrandMaterialConditionType_KUNG_FU_FIGHTER_GAUNTLET CraftRecipeBrandMaterialConditionType = "kung-fu-fighter-gauntlet"
	CraftRecipeBrandMaterialConditionType_SOUL_FIGHTER_GAUNTLET CraftRecipeBrandMaterialConditionType = "soul-fighter-gauntlet"
	CraftRecipeBrandMaterialConditionType_SHOOTER_GUN CraftRecipeBrandMaterialConditionType = "shooter-gun"
	CraftRecipeBrandMaterialConditionType_RUNE_1 CraftRecipeBrandMaterialConditionType = "rune-1"
	CraftRecipeBrandMaterialConditionType_RUNE_2 CraftRecipeBrandMaterialConditionType = "rune-2"
	CraftRecipeBrandMaterialConditionType_WEAPON_ENCHANT_GEM CraftRecipeBrandMaterialConditionType = "weapon-enchant-gem"
	CraftRecipeBrandMaterialConditionType_WEAPON_ENCHANT_GEM_1 CraftRecipeBrandMaterialConditionType = "weapon-enchant-gem-1"
	CraftRecipeBrandMaterialConditionType_WEAPON_ENCHANT_GEM_2 CraftRecipeBrandMaterialConditionType = "weapon-enchant-gem-2"
	CraftRecipeBrandMaterialConditionType_GREAT_SWORD CraftRecipeBrandMaterialConditionType = "great-sword"
	CraftRecipeBrandMaterialConditionType_LONG_BOW CraftRecipeBrandMaterialConditionType = "long-bow"
	CraftRecipeBrandMaterialConditionType_SPEAR CraftRecipeBrandMaterialConditionType = "spear"
	CraftRecipeBrandMaterialConditionType_ORB CraftRecipeBrandMaterialConditionType = "orb"
	CraftRecipeBrandMaterialConditionType_DUAL_BLADE CraftRecipeBrandMaterialConditionType = "dual-blade"
	CraftRecipeBrandMaterialConditionType_NOVA CraftRecipeBrandMaterialConditionType = "nova"
	CraftRecipeBrandMaterialConditionType_BADGE_1 CraftRecipeBrandMaterialConditionType = "badge-1"
	CraftRecipeBrandMaterialConditionType_BADGE_2 CraftRecipeBrandMaterialConditionType = "badge-2"
	CraftRecipeBrandMaterialConditionType_BADGE_3 CraftRecipeBrandMaterialConditionType = "badge-3"
	CraftRecipeBrandMaterialConditionType_BADGE_APPEARANCE CraftRecipeBrandMaterialConditionType = "badge-appearance"
	CraftRecipeBrandMaterialConditionType_ACCESSORY_ENCHANT_GEM CraftRecipeBrandMaterialConditionType = "accessory-enchant-gem"
	CraftRecipeBrandMaterialConditionType_RING_ENCHANT_GEM_1 CraftRecipeBrandMaterialConditionType = "ring-enchant-gem-1"
	CraftRecipeBrandMaterialConditionType_RING_ENCHANT_GEM_2 CraftRecipeBrandMaterialConditionType = "ring-enchant-gem-2"
	CraftRecipeBrandMaterialConditionType_RING_ENCHANT_GEM_3 CraftRecipeBrandMaterialConditionType = "ring-enchant-gem-3"
	CraftRecipeBrandMaterialConditionType_EARRING_ENCHANT_GEM_1 CraftRecipeBrandMaterialConditionType = "earring-enchant-gem-1"
	CraftRecipeBrandMaterialConditionType_EARRING_ENCHANT_GEM_2 CraftRecipeBrandMaterialConditionType = "earring-enchant-gem-2"
	CraftRecipeBrandMaterialConditionType_EARRING_ENCHANT_GEM_3 CraftRecipeBrandMaterialConditionType = "earring-enchant-gem-3"
	CraftRecipeBrandMaterialConditionType_NECKLACE_ENCHANT_GEM_1 CraftRecipeBrandMaterialConditionType = "necklace-enchant-gem-1"
	CraftRecipeBrandMaterialConditionType_NECKLACE_ENCHANT_GEM_2 CraftRecipeBrandMaterialConditionType = "necklace-enchant-gem-2"
	CraftRecipeBrandMaterialConditionType_NECKLACE_ENCHANT_GEM_3 CraftRecipeBrandMaterialConditionType = "necklace-enchant-gem-3"
	CraftRecipeBrandMaterialConditionType_BELT_ENCHANT_GEM_1 CraftRecipeBrandMaterialConditionType = "belt-enchant-gem-1"
	CraftRecipeBrandMaterialConditionType_BELT_ENCHANT_GEM_2 CraftRecipeBrandMaterialConditionType = "belt-enchant-gem-2"
	CraftRecipeBrandMaterialConditionType_BELT_ENCHANT_GEM_3 CraftRecipeBrandMaterialConditionType = "belt-enchant-gem-3"
	CraftRecipeBrandMaterialConditionType_BRACELET_ENCHANT_GEM_1 CraftRecipeBrandMaterialConditionType = "bracelet-enchant-gem-1"
	CraftRecipeBrandMaterialConditionType_BRACELET_ENCHANT_GEM_2 CraftRecipeBrandMaterialConditionType = "bracelet-enchant-gem-2"
	CraftRecipeBrandMaterialConditionType_BRACELET_ENCHANT_GEM_3 CraftRecipeBrandMaterialConditionType = "bracelet-enchant-gem-3"
	CraftRecipeBrandMaterialConditionType_GLOVES_ENCHANT_GEM_1 CraftRecipeBrandMaterialConditionType = "gloves-enchant-gem-1"
	CraftRecipeBrandMaterialConditionType_GLOVES_ENCHANT_GEM_2 CraftRecipeBrandMaterialConditionType = "gloves-enchant-gem-2"
	CraftRecipeBrandMaterialConditionType_GLOVES_ENCHANT_GEM_3 CraftRecipeBrandMaterialConditionType = "gloves-enchant-gem-3"
	CraftRecipeBrandMaterialConditionType_INSTRUMENT CraftRecipeBrandMaterialConditionType = "instrument"
	CraftRecipeBrandMaterialConditionType_ARMLET_1 CraftRecipeBrandMaterialConditionType = "armlet-1"
	CraftRecipeBrandMaterialConditionType_ARMLET_2 CraftRecipeBrandMaterialConditionType = "armlet-2"
)

func (t *CraftRecipeBrandMaterialConditionType) UnmarshalText(text []byte) error {
	*t = CraftRecipeBrandMaterialConditionType(string(text))
	return nil
}


// CraftRecipeDeliveryMethod 枚举类型定义
type CraftRecipeDeliveryMethod string

const (
	CraftRecipeDeliveryMethod_FREE CraftRecipeDeliveryMethod = "free"
	CraftRecipeDeliveryMethod_POST_BOX CraftRecipeDeliveryMethod = "post-box"
	CraftRecipeDeliveryMethod_ACCOUNT_WAREHOUSE CraftRecipeDeliveryMethod = "account-warehouse"
)

func (t *CraftRecipeDeliveryMethod) UnmarshalText(text []byte) error {
	*t = CraftRecipeDeliveryMethod(string(text))
	return nil
}


// CraftRecipeRecipeType 枚举类型定义
type CraftRecipeRecipeType string

const (
	CraftRecipeRecipeType_NORMAL CraftRecipeRecipeType = "normal"
	CraftRecipeRecipeType_QUICK CraftRecipeRecipeType = "quick"
	CraftRecipeRecipeType_MASSIVE CraftRecipeRecipeType = "massive"
)

func (t *CraftRecipeRecipeType) UnmarshalText(text []byte) error {
	*t = CraftRecipeRecipeType(string(text))
	return nil
}


// CraftRecipeUseState 枚举类型定义
type CraftRecipeUseState string

const (
	CraftRecipeUseState_INVALID_STATE CraftRecipeUseState = "invalid-state"
	CraftRecipeUseState_NO_MORE_USE CraftRecipeUseState = "no-more-use"
	CraftRecipeUseState_IN_USE CraftRecipeUseState = "in-use"
)

func (t *CraftRecipeUseState) UnmarshalText(text []byte) error {
	*t = CraftRecipeUseState(string(text))
	return nil
}

