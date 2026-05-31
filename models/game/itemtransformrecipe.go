package game

import (
	"bnszs-data/models"
)

// Itemtransformrecipe 模型
type Itemtransformrecipe struct {
	models.Record
	Alias                                 string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher                             ItemtransformrecipePublisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	UpgradeGrocery                        string `bns:"upgrade-grocery;max:0" json:"upgrade-grocery" xml:"upgrade-grocery,attr"`
	RequiredInvenCapacity                 int8 `bns:"required-inven-capacity;min:1;max:4;default:1" json:"required-inven-capacity" xml:"required-inven-capacity,attr"`
	MoneyCost                             int32 `bns:"money-cost;max:2000000000;default:0" json:"money-cost" xml:"money-cost,attr"`
	MainIngredient                        string `bns:"main-ingredient;max:0" json:"main-ingredient" xml:"main-ingredient,attr"`
	MainIngredientConditionType           ItemtransformrecipeMainIngredientConditionType `bns:"main-ingredient-condition-type;max:0;default:all" json:"main-ingredient-condition-type" xml:"main-ingredient-condition-type,attr"`
	MainIngredientMinLevel                int8 `bns:"main-ingredient-min-level;min:1;max:100;default:1" json:"main-ingredient-min-level" xml:"main-ingredient-min-level,attr"`
	MainIngredientStackCount              int16 `bns:"main-ingredient-stack-count;max:10000;default:0" json:"main-ingredient-stack-count" xml:"main-ingredient-stack-count,attr"`
	MainIngredientTitleName               string `bns:"main-ingredient-title-name;max:0" json:"main-ingredient-title-name" xml:"main-ingredient-title-name,attr"`
	MainIngredientTitleItem               string `bns:"main-ingredient-title-item;max:0" json:"main-ingredient-title-item" xml:"main-ingredient-title-item,attr"`
	KeepMainIngredientWeaponGemSlot       bool `bns:"keep-main-ingredient-weapon-gem-slot;max:0;default:n" json:"keep-main-ingredient-weapon-gem-slot" xml:"keep-main-ingredient-weapon-gem-slot,attr"`
	KeepMainIngredientWeaponAppearance    bool `bns:"keep-main-ingredient-weapon-appearance;max:0;default:n" json:"keep-main-ingredient-weapon-appearance" xml:"keep-main-ingredient-weapon-appearance,attr"`
	KeepMainIngredientSpirit              bool `bns:"keep-main-ingredient-spirit;max:0;default:n" json:"keep-main-ingredient-spirit" xml:"keep-main-ingredient-spirit,attr"`
	ConsumeMainIngredient                 bool `bns:"consume-main-ingredient;max:0;default:n" json:"consume-main-ingredient" xml:"consume-main-ingredient,attr"`
	SubIngredient                         []string `bns:"sub-ingredient;repeat:7;max:0" json:"sub-ingredient" xml:"sub-ingredient,attr"`
	SubIngredientConditionType            ItemtransformrecipeSubIngredientConditionType `bns:"sub-ingredient-condition-type;repeat:7;max:0;default:all" json:"sub-ingredient-condition-type" xml:"sub-ingredient-condition-type,attr"`
	SubIngredientMinLevel                 []int8 `bns:"sub-ingredient-min-level;repeat:7;min:1;max:100;default:1" json:"sub-ingredient-min-level" xml:"sub-ingredient-min-level,attr"`
	SubIngredientStackCount               []int16 `bns:"sub-ingredient-stack-count;repeat:7;max:10000;default:0" json:"sub-ingredient-stack-count" xml:"sub-ingredient-stack-count,attr"`
	SubIngredientTitleName                []string `bns:"sub-ingredient-title-name;repeat:7;max:0" json:"sub-ingredient-title-name" xml:"sub-ingredient-title-name,attr"`
	SubIngredientTitleItem                []string `bns:"sub-ingredient-title-item;repeat:7;max:0" json:"sub-ingredient-title-item" xml:"sub-ingredient-title-item,attr"`
	ConsumeSubIngredient                  bool `bns:"consume-sub-ingredient;max:0;default:n" json:"consume-sub-ingredient" xml:"consume-sub-ingredient,attr"`
	FixedIngredient                       []string `bns:"fixed-ingredient;repeat:8;max:0" json:"fixed-ingredient" xml:"fixed-ingredient,attr"`
	FixedIngredientStackCount             []int16 `bns:"fixed-ingredient-stack-count;repeat:8;max:10000;default:0" json:"fixed-ingredient-stack-count" xml:"fixed-ingredient-stack-count,attr"`
	ConsumeFixedIngredient                bool `bns:"consume-fixed-ingredient;max:0;default:y" json:"consume-fixed-ingredient" xml:"consume-fixed-ingredient,attr"`
	SpecialFixedIndex                     int8 `bns:"special-fixed-index;min:-128;max:127;default:0" json:"special-fixed-index" xml:"special-fixed-index,attr"`
	EnableBatchTransform                  bool `bns:"enable-batch-transform;max:0;default:false" json:"enable-batch-transform" xml:"enable-batch-transform,attr"`
	IsFixedResultRecipe                   bool `bns:"is-fixed-result-recipe;max:0;default:false" json:"is-fixed-result-recipe" xml:"is-fixed-result-recipe,attr"`
	RareItemSuccessProbability            int16 `bns:"rare-item-success-probability;max:1000;default:0" json:"rare-item-success-probability" xml:"rare-item-success-probability,attr"`
	RareItem                              []string `bns:"rare-item;repeat:10;max:0" json:"rare-item" xml:"rare-item,attr"`
	RareItemTotalCount                    int8 `bns:"rare-item-total-count;max:10;default:0" json:"rare-item-total-count" xml:"rare-item-total-count,attr"`
	RareItemSelectCount                   int8 `bns:"rare-item-select-count;max:4;default:0" json:"rare-item-select-count" xml:"rare-item-select-count,attr"`
	RareItemStackCount                    []int16 `bns:"rare-item-stack-count;repeat:10;max:100;default:0" json:"rare-item-stack-count" xml:"rare-item-stack-count,attr"`
	NormalItemSuccessProbability          int16 `bns:"normal-item-success-probability;max:1000;default:0" json:"normal-item-success-probability" xml:"normal-item-success-probability,attr"`
	NormalItem                            []string `bns:"normal-item;repeat:10;max:0" json:"normal-item" xml:"normal-item,attr"`
	NormalItemTotalCount                  int8 `bns:"normal-item-total-count;max:10;default:0" json:"normal-item-total-count" xml:"normal-item-total-count,attr"`
	NormalItemSelectCount                 int8 `bns:"normal-item-select-count;max:4;default:0" json:"normal-item-select-count" xml:"normal-item-select-count,attr"`
	NormalItemStackCount                  []int16 `bns:"normal-item-stack-count;repeat:10;max:100;default:0" json:"normal-item-stack-count" xml:"normal-item-stack-count,attr"`
	PremiumItem                           []string `bns:"premium-item;repeat:10;max:0" json:"premium-item" xml:"premium-item,attr"`
	PremiumItemTotalCount                 int8 `bns:"premium-item-total-count;max:10;default:0" json:"premium-item-total-count" xml:"premium-item-total-count,attr"`
	PremiumItemSelectCount                int8 `bns:"premium-item-select-count;max:4;default:0" json:"premium-item-select-count" xml:"premium-item-select-count,attr"`
	PremiumItemStackCount                 []int16 `bns:"premium-item-stack-count;repeat:10;max:100;default:0" json:"premium-item-stack-count" xml:"premium-item-stack-count,attr"`
	RandomItemSuccessProbability          int16 `bns:"random-item-success-probability;max:100;default:0" json:"random-item-success-probability" xml:"random-item-success-probability,attr"`
	RandomItem                            []string `bns:"random-item;repeat:10;max:0" json:"random-item" xml:"random-item,attr"`
	RandomItemTotalCount                  int8 `bns:"random-item-total-count;max:10;default:0" json:"random-item-total-count" xml:"random-item-total-count,attr"`
	RandomItemSelectPropWeight            []int16 `bns:"random-item-select-prop-weight;repeat:10;max:1000;default:0" json:"random-item-select-prop-weight" xml:"random-item-select-prop-weight,attr"`
	RandomFailureMileageSave              bool `bns:"random-failure-mileage-save;max:0;default:n" json:"random-failure-mileage-save" xml:"random-failure-mileage-save,attr"`
	RandomFailureMileageDistributionType  string `bns:"random-failure-mileage-distribution-type;max:0" json:"random-failure-mileage-distribution-type" xml:"random-failure-mileage-distribution-type,attr"`
	RandomFailureMileageInfluenceRecipe   []string `bns:"random-failure-mileage-influence-recipe;repeat:2;max:0" json:"random-failure-mileage-influence-recipe" xml:"random-failure-mileage-influence-recipe,attr"`
	RandomRetryCost                       string `bns:"random-retry-cost;max:0" json:"random-retry-cost" xml:"random-retry-cost,attr"`
	MainIngredientWeaponGemType           ItemtransformrecipeMainIngredientWeaponGemType `bns:"main-ingredient-weapon-gem-type;max:0;default:none" json:"main-ingredient-weapon-gem-type" xml:"main-ingredient-weapon-gem-type,attr"`
	MainIngredientWeaponGemLevel          int16 `bns:"main-ingredient-weapon-gem-level;min:-32768;max:32767;default:0" json:"main-ingredient-weapon-gem-level" xml:"main-ingredient-weapon-gem-level,attr"`
	MainIngredientWeaponGemGrade          int8 `bns:"main-ingredient-weapon-gem-grade;min:-128;max:127;default:0" json:"main-ingredient-weapon-gem-grade" xml:"main-ingredient-weapon-gem-grade,attr"`
	SubIngredientWeaponGemType            ItemtransformrecipeSubIngredientWeaponGemType `bns:"sub-ingredient-weapon-gem-type;repeat:7;max:0;default:none" json:"sub-ingredient-weapon-gem-type" xml:"sub-ingredient-weapon-gem-type,attr"`
	SubIngredientWeaponGemLevel           []int16 `bns:"sub-ingredient-weapon-gem-level;repeat:7;min:-32768;max:32767;default:0" json:"sub-ingredient-weapon-gem-level" xml:"sub-ingredient-weapon-gem-level,attr"`
	SubIngredientWeaponGemGrade           []int8 `bns:"sub-ingredient-weapon-gem-grade;repeat:7;min:-128;max:127;default:0" json:"sub-ingredient-weapon-gem-grade" xml:"sub-ingredient-weapon-gem-grade,attr"`
	WeaponGemTransformFailProbability     int16 `bns:"weapon-gem-transform-fail-probability;max:100;default:0" json:"weapon-gem-transform-fail-probability" xml:"weapon-gem-transform-fail-probability,attr"`
	TitleItem                             string `bns:"title-item;max:0" json:"title-item" xml:"title-item,attr"`
	TitleName                             string `bns:"title-name;max:0" json:"title-name" xml:"title-name,attr"`
	TitleReward                           string `bns:"title-reward;max:0" json:"title-reward" xml:"title-reward,attr"`
	UpperCategory                         ItemtransformrecipeUpperCategory `bns:"upper-category;max:0;default:none" json:"upper-category" xml:"upper-category,attr"`
	Category                              ItemtransformrecipeCategory `bns:"category;max:0;default:none" json:"category" xml:"category,attr"`
	UseRandom                             bool `bns:"use-random;max:0;default:n" json:"use-random" xml:"use-random,attr"`
	FailEffect                            string `bns:"fail-effect;max:0" json:"fail-effect" xml:"fail-effect,attr"`
	Quest                                 string `bns:"quest;max:0" json:"quest" xml:"quest,attr"`
	BmIngredientRecipe                    bool `bns:"bm-ingredient-recipe;max:0;default:n" json:"bm-ingredient-recipe" xml:"bm-ingredient-recipe,attr"`
	Warning                               ItemtransformrecipeWarning `bns:"warning;max:0;default:none" json:"warning" xml:"warning,attr"`
	EventIndex                            int8 `bns:"event-index;min:-128;max:127;default:0" json:"event-index" xml:"event-index,attr"`
	RecipeScore                           int32 `bns:"recipe-score;max:200000;default:0" json:"recipe-score" xml:"recipe-score,attr"`
	RecipeSeries                          ItemtransformrecipeRecipeSeries `bns:"recipe-series;max:0;default:none" json:"recipe-series" xml:"recipe-series,attr"`
	DefiniteDiscountMinimumValue          int8 `bns:"definite-discount-minimum-value;max:100;default:0" json:"definite-discount-minimum-value" xml:"definite-discount-minimum-value,attr"`
}

// 指定表名
func (Itemtransformrecipe) TableName() string {
	return "ItemtransformrecipeData.xml"
}

// 指定版本
func (Itemtransformrecipe) TableVersion() string {
	return "5.4"
}


// ItemtransformrecipePublisher 枚举类型定义
type ItemtransformrecipePublisher string

const (
	ItemtransformrecipePublisher_NONE ItemtransformrecipePublisher = "NONE"
	ItemtransformrecipePublisher_NCK ItemtransformrecipePublisher = "NCK"
	ItemtransformrecipePublisher_NCA ItemtransformrecipePublisher = "NCA"
	ItemtransformrecipePublisher_NCJ ItemtransformrecipePublisher = "NCJ"
	ItemtransformrecipePublisher_NCT ItemtransformrecipePublisher = "NCT"
	ItemtransformrecipePublisher_INV ItemtransformrecipePublisher = "INV"
	ItemtransformrecipePublisher_TX ItemtransformrecipePublisher = "TX"
	ItemtransformrecipePublisher_NCK_NEO_GOLD ItemtransformrecipePublisher = "NCK_NEO_GOLD"
)

func (t *ItemtransformrecipePublisher) UnmarshalText(text []byte) error {
	*t = ItemtransformrecipePublisher(string(text))
	return nil
}


// ItemtransformrecipeMainIngredientConditionType 枚举类型定义
type ItemtransformrecipeMainIngredientConditionType string

const (
	ItemtransformrecipeMainIngredientConditionType_NONE ItemtransformrecipeMainIngredientConditionType = "none"
	ItemtransformrecipeMainIngredientConditionType_ALL ItemtransformrecipeMainIngredientConditionType = "all"
	ItemtransformrecipeMainIngredientConditionType_WEAPON ItemtransformrecipeMainIngredientConditionType = "weapon"
	ItemtransformrecipeMainIngredientConditionType_SWORD ItemtransformrecipeMainIngredientConditionType = "sword"
	ItemtransformrecipeMainIngredientConditionType_BLADE_MASTER_SWORD ItemtransformrecipeMainIngredientConditionType = "blade-master-sword"
	ItemtransformrecipeMainIngredientConditionType_LYN_SWORD ItemtransformrecipeMainIngredientConditionType = "lyn-sword"
	ItemtransformrecipeMainIngredientConditionType_GAUNTLET ItemtransformrecipeMainIngredientConditionType = "gauntlet"
	ItemtransformrecipeMainIngredientConditionType_STAFF ItemtransformrecipeMainIngredientConditionType = "staff"
	ItemtransformrecipeMainIngredientConditionType_AURA_BANGLE ItemtransformrecipeMainIngredientConditionType = "aura-bangle"
	ItemtransformrecipeMainIngredientConditionType_DAGGER ItemtransformrecipeMainIngredientConditionType = "dagger"
	ItemtransformrecipeMainIngredientConditionType_AXE ItemtransformrecipeMainIngredientConditionType = "axe"
	ItemtransformrecipeMainIngredientConditionType_ACCESSORY ItemtransformrecipeMainIngredientConditionType = "accessory"
	ItemtransformrecipeMainIngredientConditionType_RING ItemtransformrecipeMainIngredientConditionType = "ring"
	ItemtransformrecipeMainIngredientConditionType_EARRING ItemtransformrecipeMainIngredientConditionType = "earring"
	ItemtransformrecipeMainIngredientConditionType_NECKLACE ItemtransformrecipeMainIngredientConditionType = "necklace"
	ItemtransformrecipeMainIngredientConditionType_BELT ItemtransformrecipeMainIngredientConditionType = "belt"
	ItemtransformrecipeMainIngredientConditionType_BRACELET ItemtransformrecipeMainIngredientConditionType = "bracelet"
	ItemtransformrecipeMainIngredientConditionType_SOUL ItemtransformrecipeMainIngredientConditionType = "soul"
	ItemtransformrecipeMainIngredientConditionType_ASSASSIN_DAGGER ItemtransformrecipeMainIngredientConditionType = "assassin-dagger"
	ItemtransformrecipeMainIngredientConditionType_WARLOCK_DAGGER ItemtransformrecipeMainIngredientConditionType = "warlock-dagger"
	ItemtransformrecipeMainIngredientConditionType_GEM_1 ItemtransformrecipeMainIngredientConditionType = "gem-1"
	ItemtransformrecipeMainIngredientConditionType_GEM_2 ItemtransformrecipeMainIngredientConditionType = "gem-2"
	ItemtransformrecipeMainIngredientConditionType_GEM_3 ItemtransformrecipeMainIngredientConditionType = "gem-3"
	ItemtransformrecipeMainIngredientConditionType_GEM_4 ItemtransformrecipeMainIngredientConditionType = "gem-4"
	ItemtransformrecipeMainIngredientConditionType_GEM_5 ItemtransformrecipeMainIngredientConditionType = "gem-5"
	ItemtransformrecipeMainIngredientConditionType_GEM_6 ItemtransformrecipeMainIngredientConditionType = "gem-6"
	ItemtransformrecipeMainIngredientConditionType_GEM_7 ItemtransformrecipeMainIngredientConditionType = "gem-7"
	ItemtransformrecipeMainIngredientConditionType_GEM_8 ItemtransformrecipeMainIngredientConditionType = "gem-8"
	ItemtransformrecipeMainIngredientConditionType_SOUL_2 ItemtransformrecipeMainIngredientConditionType = "soul-2"
	ItemtransformrecipeMainIngredientConditionType_GLOVES ItemtransformrecipeMainIngredientConditionType = "gloves"
	ItemtransformrecipeMainIngredientConditionType_PET_1 ItemtransformrecipeMainIngredientConditionType = "pet-1"
	ItemtransformrecipeMainIngredientConditionType_PET_2 ItemtransformrecipeMainIngredientConditionType = "pet-2"
	ItemtransformrecipeMainIngredientConditionType_KUNG_FU_FIGHTER_GAUNTLET ItemtransformrecipeMainIngredientConditionType = "kung-fu-fighter-gauntlet"
	ItemtransformrecipeMainIngredientConditionType_SOUL_FIGHTER_GAUNTLET ItemtransformrecipeMainIngredientConditionType = "soul-fighter-gauntlet"
	ItemtransformrecipeMainIngredientConditionType_SHOOTER_GUN ItemtransformrecipeMainIngredientConditionType = "shooter-gun"
	ItemtransformrecipeMainIngredientConditionType_RUNE_1 ItemtransformrecipeMainIngredientConditionType = "rune-1"
	ItemtransformrecipeMainIngredientConditionType_RUNE_2 ItemtransformrecipeMainIngredientConditionType = "rune-2"
	ItemtransformrecipeMainIngredientConditionType_WEAPON_ENCHANT_GEM ItemtransformrecipeMainIngredientConditionType = "weapon-enchant-gem"
	ItemtransformrecipeMainIngredientConditionType_WEAPON_ENCHANT_GEM_1 ItemtransformrecipeMainIngredientConditionType = "weapon-enchant-gem-1"
	ItemtransformrecipeMainIngredientConditionType_WEAPON_ENCHANT_GEM_2 ItemtransformrecipeMainIngredientConditionType = "weapon-enchant-gem-2"
	ItemtransformrecipeMainIngredientConditionType_GREAT_SWORD ItemtransformrecipeMainIngredientConditionType = "great-sword"
	ItemtransformrecipeMainIngredientConditionType_LONG_BOW ItemtransformrecipeMainIngredientConditionType = "long-bow"
	ItemtransformrecipeMainIngredientConditionType_SPEAR ItemtransformrecipeMainIngredientConditionType = "spear"
	ItemtransformrecipeMainIngredientConditionType_ORB ItemtransformrecipeMainIngredientConditionType = "orb"
	ItemtransformrecipeMainIngredientConditionType_DUAL_BLADE ItemtransformrecipeMainIngredientConditionType = "dual-blade"
	ItemtransformrecipeMainIngredientConditionType_NOVA ItemtransformrecipeMainIngredientConditionType = "nova"
	ItemtransformrecipeMainIngredientConditionType_BADGE_1 ItemtransformrecipeMainIngredientConditionType = "badge-1"
	ItemtransformrecipeMainIngredientConditionType_BADGE_2 ItemtransformrecipeMainIngredientConditionType = "badge-2"
	ItemtransformrecipeMainIngredientConditionType_BADGE_3 ItemtransformrecipeMainIngredientConditionType = "badge-3"
	ItemtransformrecipeMainIngredientConditionType_BADGE_APPEARANCE ItemtransformrecipeMainIngredientConditionType = "badge-appearance"
	ItemtransformrecipeMainIngredientConditionType_ACCESSORY_ENCHANT_GEM ItemtransformrecipeMainIngredientConditionType = "accessory-enchant-gem"
	ItemtransformrecipeMainIngredientConditionType_RING_ENCHANT_GEM_1 ItemtransformrecipeMainIngredientConditionType = "ring-enchant-gem-1"
	ItemtransformrecipeMainIngredientConditionType_RING_ENCHANT_GEM_2 ItemtransformrecipeMainIngredientConditionType = "ring-enchant-gem-2"
	ItemtransformrecipeMainIngredientConditionType_RING_ENCHANT_GEM_3 ItemtransformrecipeMainIngredientConditionType = "ring-enchant-gem-3"
	ItemtransformrecipeMainIngredientConditionType_EARRING_ENCHANT_GEM_1 ItemtransformrecipeMainIngredientConditionType = "earring-enchant-gem-1"
	ItemtransformrecipeMainIngredientConditionType_EARRING_ENCHANT_GEM_2 ItemtransformrecipeMainIngredientConditionType = "earring-enchant-gem-2"
	ItemtransformrecipeMainIngredientConditionType_EARRING_ENCHANT_GEM_3 ItemtransformrecipeMainIngredientConditionType = "earring-enchant-gem-3"
	ItemtransformrecipeMainIngredientConditionType_NECKLACE_ENCHANT_GEM_1 ItemtransformrecipeMainIngredientConditionType = "necklace-enchant-gem-1"
	ItemtransformrecipeMainIngredientConditionType_NECKLACE_ENCHANT_GEM_2 ItemtransformrecipeMainIngredientConditionType = "necklace-enchant-gem-2"
	ItemtransformrecipeMainIngredientConditionType_NECKLACE_ENCHANT_GEM_3 ItemtransformrecipeMainIngredientConditionType = "necklace-enchant-gem-3"
	ItemtransformrecipeMainIngredientConditionType_BELT_ENCHANT_GEM_1 ItemtransformrecipeMainIngredientConditionType = "belt-enchant-gem-1"
	ItemtransformrecipeMainIngredientConditionType_BELT_ENCHANT_GEM_2 ItemtransformrecipeMainIngredientConditionType = "belt-enchant-gem-2"
	ItemtransformrecipeMainIngredientConditionType_BELT_ENCHANT_GEM_3 ItemtransformrecipeMainIngredientConditionType = "belt-enchant-gem-3"
	ItemtransformrecipeMainIngredientConditionType_BRACELET_ENCHANT_GEM_1 ItemtransformrecipeMainIngredientConditionType = "bracelet-enchant-gem-1"
	ItemtransformrecipeMainIngredientConditionType_BRACELET_ENCHANT_GEM_2 ItemtransformrecipeMainIngredientConditionType = "bracelet-enchant-gem-2"
	ItemtransformrecipeMainIngredientConditionType_BRACELET_ENCHANT_GEM_3 ItemtransformrecipeMainIngredientConditionType = "bracelet-enchant-gem-3"
	ItemtransformrecipeMainIngredientConditionType_GLOVES_ENCHANT_GEM_1 ItemtransformrecipeMainIngredientConditionType = "gloves-enchant-gem-1"
	ItemtransformrecipeMainIngredientConditionType_GLOVES_ENCHANT_GEM_2 ItemtransformrecipeMainIngredientConditionType = "gloves-enchant-gem-2"
	ItemtransformrecipeMainIngredientConditionType_GLOVES_ENCHANT_GEM_3 ItemtransformrecipeMainIngredientConditionType = "gloves-enchant-gem-3"
	ItemtransformrecipeMainIngredientConditionType_INSTRUMENT ItemtransformrecipeMainIngredientConditionType = "instrument"
	ItemtransformrecipeMainIngredientConditionType_ARMLET_1 ItemtransformrecipeMainIngredientConditionType = "armlet-1"
	ItemtransformrecipeMainIngredientConditionType_ARMLET_2 ItemtransformrecipeMainIngredientConditionType = "armlet-2"
)

func (t *ItemtransformrecipeMainIngredientConditionType) UnmarshalText(text []byte) error {
	*t = ItemtransformrecipeMainIngredientConditionType(string(text))
	return nil
}


// ItemtransformrecipeSubIngredientConditionType 枚举类型定义
type ItemtransformrecipeSubIngredientConditionType string

const (
	ItemtransformrecipeSubIngredientConditionType_NONE ItemtransformrecipeSubIngredientConditionType = "none"
	ItemtransformrecipeSubIngredientConditionType_ALL ItemtransformrecipeSubIngredientConditionType = "all"
	ItemtransformrecipeSubIngredientConditionType_WEAPON ItemtransformrecipeSubIngredientConditionType = "weapon"
	ItemtransformrecipeSubIngredientConditionType_SWORD ItemtransformrecipeSubIngredientConditionType = "sword"
	ItemtransformrecipeSubIngredientConditionType_BLADE_MASTER_SWORD ItemtransformrecipeSubIngredientConditionType = "blade-master-sword"
	ItemtransformrecipeSubIngredientConditionType_LYN_SWORD ItemtransformrecipeSubIngredientConditionType = "lyn-sword"
	ItemtransformrecipeSubIngredientConditionType_GAUNTLET ItemtransformrecipeSubIngredientConditionType = "gauntlet"
	ItemtransformrecipeSubIngredientConditionType_STAFF ItemtransformrecipeSubIngredientConditionType = "staff"
	ItemtransformrecipeSubIngredientConditionType_AURA_BANGLE ItemtransformrecipeSubIngredientConditionType = "aura-bangle"
	ItemtransformrecipeSubIngredientConditionType_DAGGER ItemtransformrecipeSubIngredientConditionType = "dagger"
	ItemtransformrecipeSubIngredientConditionType_AXE ItemtransformrecipeSubIngredientConditionType = "axe"
	ItemtransformrecipeSubIngredientConditionType_ACCESSORY ItemtransformrecipeSubIngredientConditionType = "accessory"
	ItemtransformrecipeSubIngredientConditionType_RING ItemtransformrecipeSubIngredientConditionType = "ring"
	ItemtransformrecipeSubIngredientConditionType_EARRING ItemtransformrecipeSubIngredientConditionType = "earring"
	ItemtransformrecipeSubIngredientConditionType_NECKLACE ItemtransformrecipeSubIngredientConditionType = "necklace"
	ItemtransformrecipeSubIngredientConditionType_BELT ItemtransformrecipeSubIngredientConditionType = "belt"
	ItemtransformrecipeSubIngredientConditionType_BRACELET ItemtransformrecipeSubIngredientConditionType = "bracelet"
	ItemtransformrecipeSubIngredientConditionType_SOUL ItemtransformrecipeSubIngredientConditionType = "soul"
	ItemtransformrecipeSubIngredientConditionType_ASSASSIN_DAGGER ItemtransformrecipeSubIngredientConditionType = "assassin-dagger"
	ItemtransformrecipeSubIngredientConditionType_WARLOCK_DAGGER ItemtransformrecipeSubIngredientConditionType = "warlock-dagger"
	ItemtransformrecipeSubIngredientConditionType_GEM_1 ItemtransformrecipeSubIngredientConditionType = "gem-1"
	ItemtransformrecipeSubIngredientConditionType_GEM_2 ItemtransformrecipeSubIngredientConditionType = "gem-2"
	ItemtransformrecipeSubIngredientConditionType_GEM_3 ItemtransformrecipeSubIngredientConditionType = "gem-3"
	ItemtransformrecipeSubIngredientConditionType_GEM_4 ItemtransformrecipeSubIngredientConditionType = "gem-4"
	ItemtransformrecipeSubIngredientConditionType_GEM_5 ItemtransformrecipeSubIngredientConditionType = "gem-5"
	ItemtransformrecipeSubIngredientConditionType_GEM_6 ItemtransformrecipeSubIngredientConditionType = "gem-6"
	ItemtransformrecipeSubIngredientConditionType_GEM_7 ItemtransformrecipeSubIngredientConditionType = "gem-7"
	ItemtransformrecipeSubIngredientConditionType_GEM_8 ItemtransformrecipeSubIngredientConditionType = "gem-8"
	ItemtransformrecipeSubIngredientConditionType_SOUL_2 ItemtransformrecipeSubIngredientConditionType = "soul-2"
	ItemtransformrecipeSubIngredientConditionType_GLOVES ItemtransformrecipeSubIngredientConditionType = "gloves"
	ItemtransformrecipeSubIngredientConditionType_PET_1 ItemtransformrecipeSubIngredientConditionType = "pet-1"
	ItemtransformrecipeSubIngredientConditionType_PET_2 ItemtransformrecipeSubIngredientConditionType = "pet-2"
	ItemtransformrecipeSubIngredientConditionType_KUNG_FU_FIGHTER_GAUNTLET ItemtransformrecipeSubIngredientConditionType = "kung-fu-fighter-gauntlet"
	ItemtransformrecipeSubIngredientConditionType_SOUL_FIGHTER_GAUNTLET ItemtransformrecipeSubIngredientConditionType = "soul-fighter-gauntlet"
	ItemtransformrecipeSubIngredientConditionType_SHOOTER_GUN ItemtransformrecipeSubIngredientConditionType = "shooter-gun"
	ItemtransformrecipeSubIngredientConditionType_RUNE_1 ItemtransformrecipeSubIngredientConditionType = "rune-1"
	ItemtransformrecipeSubIngredientConditionType_RUNE_2 ItemtransformrecipeSubIngredientConditionType = "rune-2"
	ItemtransformrecipeSubIngredientConditionType_WEAPON_ENCHANT_GEM ItemtransformrecipeSubIngredientConditionType = "weapon-enchant-gem"
	ItemtransformrecipeSubIngredientConditionType_WEAPON_ENCHANT_GEM_1 ItemtransformrecipeSubIngredientConditionType = "weapon-enchant-gem-1"
	ItemtransformrecipeSubIngredientConditionType_WEAPON_ENCHANT_GEM_2 ItemtransformrecipeSubIngredientConditionType = "weapon-enchant-gem-2"
	ItemtransformrecipeSubIngredientConditionType_GREAT_SWORD ItemtransformrecipeSubIngredientConditionType = "great-sword"
	ItemtransformrecipeSubIngredientConditionType_LONG_BOW ItemtransformrecipeSubIngredientConditionType = "long-bow"
	ItemtransformrecipeSubIngredientConditionType_SPEAR ItemtransformrecipeSubIngredientConditionType = "spear"
	ItemtransformrecipeSubIngredientConditionType_ORB ItemtransformrecipeSubIngredientConditionType = "orb"
	ItemtransformrecipeSubIngredientConditionType_DUAL_BLADE ItemtransformrecipeSubIngredientConditionType = "dual-blade"
	ItemtransformrecipeSubIngredientConditionType_NOVA ItemtransformrecipeSubIngredientConditionType = "nova"
	ItemtransformrecipeSubIngredientConditionType_BADGE_1 ItemtransformrecipeSubIngredientConditionType = "badge-1"
	ItemtransformrecipeSubIngredientConditionType_BADGE_2 ItemtransformrecipeSubIngredientConditionType = "badge-2"
	ItemtransformrecipeSubIngredientConditionType_BADGE_3 ItemtransformrecipeSubIngredientConditionType = "badge-3"
	ItemtransformrecipeSubIngredientConditionType_BADGE_APPEARANCE ItemtransformrecipeSubIngredientConditionType = "badge-appearance"
	ItemtransformrecipeSubIngredientConditionType_ACCESSORY_ENCHANT_GEM ItemtransformrecipeSubIngredientConditionType = "accessory-enchant-gem"
	ItemtransformrecipeSubIngredientConditionType_RING_ENCHANT_GEM_1 ItemtransformrecipeSubIngredientConditionType = "ring-enchant-gem-1"
	ItemtransformrecipeSubIngredientConditionType_RING_ENCHANT_GEM_2 ItemtransformrecipeSubIngredientConditionType = "ring-enchant-gem-2"
	ItemtransformrecipeSubIngredientConditionType_RING_ENCHANT_GEM_3 ItemtransformrecipeSubIngredientConditionType = "ring-enchant-gem-3"
	ItemtransformrecipeSubIngredientConditionType_EARRING_ENCHANT_GEM_1 ItemtransformrecipeSubIngredientConditionType = "earring-enchant-gem-1"
	ItemtransformrecipeSubIngredientConditionType_EARRING_ENCHANT_GEM_2 ItemtransformrecipeSubIngredientConditionType = "earring-enchant-gem-2"
	ItemtransformrecipeSubIngredientConditionType_EARRING_ENCHANT_GEM_3 ItemtransformrecipeSubIngredientConditionType = "earring-enchant-gem-3"
	ItemtransformrecipeSubIngredientConditionType_NECKLACE_ENCHANT_GEM_1 ItemtransformrecipeSubIngredientConditionType = "necklace-enchant-gem-1"
	ItemtransformrecipeSubIngredientConditionType_NECKLACE_ENCHANT_GEM_2 ItemtransformrecipeSubIngredientConditionType = "necklace-enchant-gem-2"
	ItemtransformrecipeSubIngredientConditionType_NECKLACE_ENCHANT_GEM_3 ItemtransformrecipeSubIngredientConditionType = "necklace-enchant-gem-3"
	ItemtransformrecipeSubIngredientConditionType_BELT_ENCHANT_GEM_1 ItemtransformrecipeSubIngredientConditionType = "belt-enchant-gem-1"
	ItemtransformrecipeSubIngredientConditionType_BELT_ENCHANT_GEM_2 ItemtransformrecipeSubIngredientConditionType = "belt-enchant-gem-2"
	ItemtransformrecipeSubIngredientConditionType_BELT_ENCHANT_GEM_3 ItemtransformrecipeSubIngredientConditionType = "belt-enchant-gem-3"
	ItemtransformrecipeSubIngredientConditionType_BRACELET_ENCHANT_GEM_1 ItemtransformrecipeSubIngredientConditionType = "bracelet-enchant-gem-1"
	ItemtransformrecipeSubIngredientConditionType_BRACELET_ENCHANT_GEM_2 ItemtransformrecipeSubIngredientConditionType = "bracelet-enchant-gem-2"
	ItemtransformrecipeSubIngredientConditionType_BRACELET_ENCHANT_GEM_3 ItemtransformrecipeSubIngredientConditionType = "bracelet-enchant-gem-3"
	ItemtransformrecipeSubIngredientConditionType_GLOVES_ENCHANT_GEM_1 ItemtransformrecipeSubIngredientConditionType = "gloves-enchant-gem-1"
	ItemtransformrecipeSubIngredientConditionType_GLOVES_ENCHANT_GEM_2 ItemtransformrecipeSubIngredientConditionType = "gloves-enchant-gem-2"
	ItemtransformrecipeSubIngredientConditionType_GLOVES_ENCHANT_GEM_3 ItemtransformrecipeSubIngredientConditionType = "gloves-enchant-gem-3"
	ItemtransformrecipeSubIngredientConditionType_INSTRUMENT ItemtransformrecipeSubIngredientConditionType = "instrument"
	ItemtransformrecipeSubIngredientConditionType_ARMLET_1 ItemtransformrecipeSubIngredientConditionType = "armlet-1"
	ItemtransformrecipeSubIngredientConditionType_ARMLET_2 ItemtransformrecipeSubIngredientConditionType = "armlet-2"
)

func (t *ItemtransformrecipeSubIngredientConditionType) UnmarshalText(text []byte) error {
	*t = ItemtransformrecipeSubIngredientConditionType(string(text))
	return nil
}


// ItemtransformrecipeMainIngredientWeaponGemType 枚举类型定义
type ItemtransformrecipeMainIngredientWeaponGemType string

const (
	ItemtransformrecipeMainIngredientWeaponGemType_NONE ItemtransformrecipeMainIngredientWeaponGemType = "none"
	ItemtransformrecipeMainIngredientWeaponGemType_RUBY ItemtransformrecipeMainIngredientWeaponGemType = "ruby"
	ItemtransformrecipeMainIngredientWeaponGemType_TOPAZ ItemtransformrecipeMainIngredientWeaponGemType = "topaz"
	ItemtransformrecipeMainIngredientWeaponGemType_SAPPHIRE ItemtransformrecipeMainIngredientWeaponGemType = "sapphire"
	ItemtransformrecipeMainIngredientWeaponGemType_JADE ItemtransformrecipeMainIngredientWeaponGemType = "jade"
	ItemtransformrecipeMainIngredientWeaponGemType_AMETHYST ItemtransformrecipeMainIngredientWeaponGemType = "amethyst"
	ItemtransformrecipeMainIngredientWeaponGemType_EMERALD ItemtransformrecipeMainIngredientWeaponGemType = "emerald"
	ItemtransformrecipeMainIngredientWeaponGemType_DIAMOND ItemtransformrecipeMainIngredientWeaponGemType = "diamond"
	ItemtransformrecipeMainIngredientWeaponGemType_OBSIDIAN ItemtransformrecipeMainIngredientWeaponGemType = "obsidian"
	ItemtransformrecipeMainIngredientWeaponGemType_AMBER ItemtransformrecipeMainIngredientWeaponGemType = "amber"
	ItemtransformrecipeMainIngredientWeaponGemType_GARNET ItemtransformrecipeMainIngredientWeaponGemType = "garnet"
	ItemtransformrecipeMainIngredientWeaponGemType_AQUAMARINE ItemtransformrecipeMainIngredientWeaponGemType = "aquamarine"
	ItemtransformrecipeMainIngredientWeaponGemType_RUBY_TOPAZ ItemtransformrecipeMainIngredientWeaponGemType = "ruby-topaz"
	ItemtransformrecipeMainIngredientWeaponGemType_RUBY_SAPPHIRE ItemtransformrecipeMainIngredientWeaponGemType = "ruby-sapphire"
	ItemtransformrecipeMainIngredientWeaponGemType_RUBY_JADE ItemtransformrecipeMainIngredientWeaponGemType = "ruby-jade"
	ItemtransformrecipeMainIngredientWeaponGemType_RUBY_AMETHYST ItemtransformrecipeMainIngredientWeaponGemType = "ruby-amethyst"
	ItemtransformrecipeMainIngredientWeaponGemType_RUBY_EMERALD ItemtransformrecipeMainIngredientWeaponGemType = "ruby-emerald"
	ItemtransformrecipeMainIngredientWeaponGemType_RUBY_DIAMOND ItemtransformrecipeMainIngredientWeaponGemType = "ruby-diamond"
	ItemtransformrecipeMainIngredientWeaponGemType_TOPAZ_SAPPHIRE ItemtransformrecipeMainIngredientWeaponGemType = "topaz-sapphire"
	ItemtransformrecipeMainIngredientWeaponGemType_TOPAZ_JADE ItemtransformrecipeMainIngredientWeaponGemType = "topaz-jade"
	ItemtransformrecipeMainIngredientWeaponGemType_TOPAZ_AMETHYST ItemtransformrecipeMainIngredientWeaponGemType = "topaz-amethyst"
	ItemtransformrecipeMainIngredientWeaponGemType_TOPAZ_EMERALD ItemtransformrecipeMainIngredientWeaponGemType = "topaz-emerald"
	ItemtransformrecipeMainIngredientWeaponGemType_TOPAZ_DIAMOND ItemtransformrecipeMainIngredientWeaponGemType = "topaz-diamond"
	ItemtransformrecipeMainIngredientWeaponGemType_SAPPHIRE_JADE ItemtransformrecipeMainIngredientWeaponGemType = "sapphire-jade"
	ItemtransformrecipeMainIngredientWeaponGemType_SAPPHIRE_AMETHYST ItemtransformrecipeMainIngredientWeaponGemType = "sapphire-amethyst"
	ItemtransformrecipeMainIngredientWeaponGemType_SAPPHIRE_EMERALD ItemtransformrecipeMainIngredientWeaponGemType = "sapphire-emerald"
	ItemtransformrecipeMainIngredientWeaponGemType_SAPPHIRE_DIAMOND ItemtransformrecipeMainIngredientWeaponGemType = "sapphire-diamond"
	ItemtransformrecipeMainIngredientWeaponGemType_JADE_AMETHYST ItemtransformrecipeMainIngredientWeaponGemType = "jade-amethyst"
	ItemtransformrecipeMainIngredientWeaponGemType_JADE_EMERALD ItemtransformrecipeMainIngredientWeaponGemType = "jade-emerald"
	ItemtransformrecipeMainIngredientWeaponGemType_JADE_DIAMOND ItemtransformrecipeMainIngredientWeaponGemType = "jade-diamond"
	ItemtransformrecipeMainIngredientWeaponGemType_AMETHYST_EMERALD ItemtransformrecipeMainIngredientWeaponGemType = "amethyst-emerald"
	ItemtransformrecipeMainIngredientWeaponGemType_AMETHYST_DIAMOND ItemtransformrecipeMainIngredientWeaponGemType = "amethyst-diamond"
	ItemtransformrecipeMainIngredientWeaponGemType_EMERALD_DIAMOND ItemtransformrecipeMainIngredientWeaponGemType = "emerald-diamond"
	ItemtransformrecipeMainIngredientWeaponGemType_AQUAMARINE_DIAMOND ItemtransformrecipeMainIngredientWeaponGemType = "aquamarine-diamond"
	ItemtransformrecipeMainIngredientWeaponGemType_AMBER_DIAMOND ItemtransformrecipeMainIngredientWeaponGemType = "amber-diamond"
	ItemtransformrecipeMainIngredientWeaponGemType_OBSIDIAN_GARNET ItemtransformrecipeMainIngredientWeaponGemType = "obsidian-garnet"
	ItemtransformrecipeMainIngredientWeaponGemType_CORUNDUM_WHITE ItemtransformrecipeMainIngredientWeaponGemType = "corundum-white"
	ItemtransformrecipeMainIngredientWeaponGemType_CORUNDUM_BLACK ItemtransformrecipeMainIngredientWeaponGemType = "corundum-black"
	ItemtransformrecipeMainIngredientWeaponGemType_CORUNDUM_PINK ItemtransformrecipeMainIngredientWeaponGemType = "corundum-pink"
	ItemtransformrecipeMainIngredientWeaponGemType_CORUNDUM_YELLOW ItemtransformrecipeMainIngredientWeaponGemType = "corundum-yellow"
	ItemtransformrecipeMainIngredientWeaponGemType_CORUNDUM_BLUEGREEN ItemtransformrecipeMainIngredientWeaponGemType = "corundum-bluegreen"
	ItemtransformrecipeMainIngredientWeaponGemType_CORUNDUM_BLUE ItemtransformrecipeMainIngredientWeaponGemType = "corundum-blue"
	ItemtransformrecipeMainIngredientWeaponGemType_CORUNDUM_AQUAMARINE ItemtransformrecipeMainIngredientWeaponGemType = "corundum-aquamarine"
	ItemtransformrecipeMainIngredientWeaponGemType_CORUNDUM_AMBER ItemtransformrecipeMainIngredientWeaponGemType = "corundum-amber"
	ItemtransformrecipeMainIngredientWeaponGemType_CORUNDUM_RUBY ItemtransformrecipeMainIngredientWeaponGemType = "corundum-ruby"
	ItemtransformrecipeMainIngredientWeaponGemType_CORUNDUM_AMETHYST ItemtransformrecipeMainIngredientWeaponGemType = "corundum-amethyst"
	ItemtransformrecipeMainIngredientWeaponGemType_CORUNDUM_JADE ItemtransformrecipeMainIngredientWeaponGemType = "corundum-jade"
	ItemtransformrecipeMainIngredientWeaponGemType_AQUAMARINE_AMBER ItemtransformrecipeMainIngredientWeaponGemType = "aquamarine-amber"
)

func (t *ItemtransformrecipeMainIngredientWeaponGemType) UnmarshalText(text []byte) error {
	*t = ItemtransformrecipeMainIngredientWeaponGemType(string(text))
	return nil
}


// ItemtransformrecipeSubIngredientWeaponGemType 枚举类型定义
type ItemtransformrecipeSubIngredientWeaponGemType string

const (
	ItemtransformrecipeSubIngredientWeaponGemType_NONE ItemtransformrecipeSubIngredientWeaponGemType = "none"
	ItemtransformrecipeSubIngredientWeaponGemType_RUBY ItemtransformrecipeSubIngredientWeaponGemType = "ruby"
	ItemtransformrecipeSubIngredientWeaponGemType_TOPAZ ItemtransformrecipeSubIngredientWeaponGemType = "topaz"
	ItemtransformrecipeSubIngredientWeaponGemType_SAPPHIRE ItemtransformrecipeSubIngredientWeaponGemType = "sapphire"
	ItemtransformrecipeSubIngredientWeaponGemType_JADE ItemtransformrecipeSubIngredientWeaponGemType = "jade"
	ItemtransformrecipeSubIngredientWeaponGemType_AMETHYST ItemtransformrecipeSubIngredientWeaponGemType = "amethyst"
	ItemtransformrecipeSubIngredientWeaponGemType_EMERALD ItemtransformrecipeSubIngredientWeaponGemType = "emerald"
	ItemtransformrecipeSubIngredientWeaponGemType_DIAMOND ItemtransformrecipeSubIngredientWeaponGemType = "diamond"
	ItemtransformrecipeSubIngredientWeaponGemType_OBSIDIAN ItemtransformrecipeSubIngredientWeaponGemType = "obsidian"
	ItemtransformrecipeSubIngredientWeaponGemType_AMBER ItemtransformrecipeSubIngredientWeaponGemType = "amber"
	ItemtransformrecipeSubIngredientWeaponGemType_GARNET ItemtransformrecipeSubIngredientWeaponGemType = "garnet"
	ItemtransformrecipeSubIngredientWeaponGemType_AQUAMARINE ItemtransformrecipeSubIngredientWeaponGemType = "aquamarine"
	ItemtransformrecipeSubIngredientWeaponGemType_RUBY_TOPAZ ItemtransformrecipeSubIngredientWeaponGemType = "ruby-topaz"
	ItemtransformrecipeSubIngredientWeaponGemType_RUBY_SAPPHIRE ItemtransformrecipeSubIngredientWeaponGemType = "ruby-sapphire"
	ItemtransformrecipeSubIngredientWeaponGemType_RUBY_JADE ItemtransformrecipeSubIngredientWeaponGemType = "ruby-jade"
	ItemtransformrecipeSubIngredientWeaponGemType_RUBY_AMETHYST ItemtransformrecipeSubIngredientWeaponGemType = "ruby-amethyst"
	ItemtransformrecipeSubIngredientWeaponGemType_RUBY_EMERALD ItemtransformrecipeSubIngredientWeaponGemType = "ruby-emerald"
	ItemtransformrecipeSubIngredientWeaponGemType_RUBY_DIAMOND ItemtransformrecipeSubIngredientWeaponGemType = "ruby-diamond"
	ItemtransformrecipeSubIngredientWeaponGemType_TOPAZ_SAPPHIRE ItemtransformrecipeSubIngredientWeaponGemType = "topaz-sapphire"
	ItemtransformrecipeSubIngredientWeaponGemType_TOPAZ_JADE ItemtransformrecipeSubIngredientWeaponGemType = "topaz-jade"
	ItemtransformrecipeSubIngredientWeaponGemType_TOPAZ_AMETHYST ItemtransformrecipeSubIngredientWeaponGemType = "topaz-amethyst"
	ItemtransformrecipeSubIngredientWeaponGemType_TOPAZ_EMERALD ItemtransformrecipeSubIngredientWeaponGemType = "topaz-emerald"
	ItemtransformrecipeSubIngredientWeaponGemType_TOPAZ_DIAMOND ItemtransformrecipeSubIngredientWeaponGemType = "topaz-diamond"
	ItemtransformrecipeSubIngredientWeaponGemType_SAPPHIRE_JADE ItemtransformrecipeSubIngredientWeaponGemType = "sapphire-jade"
	ItemtransformrecipeSubIngredientWeaponGemType_SAPPHIRE_AMETHYST ItemtransformrecipeSubIngredientWeaponGemType = "sapphire-amethyst"
	ItemtransformrecipeSubIngredientWeaponGemType_SAPPHIRE_EMERALD ItemtransformrecipeSubIngredientWeaponGemType = "sapphire-emerald"
	ItemtransformrecipeSubIngredientWeaponGemType_SAPPHIRE_DIAMOND ItemtransformrecipeSubIngredientWeaponGemType = "sapphire-diamond"
	ItemtransformrecipeSubIngredientWeaponGemType_JADE_AMETHYST ItemtransformrecipeSubIngredientWeaponGemType = "jade-amethyst"
	ItemtransformrecipeSubIngredientWeaponGemType_JADE_EMERALD ItemtransformrecipeSubIngredientWeaponGemType = "jade-emerald"
	ItemtransformrecipeSubIngredientWeaponGemType_JADE_DIAMOND ItemtransformrecipeSubIngredientWeaponGemType = "jade-diamond"
	ItemtransformrecipeSubIngredientWeaponGemType_AMETHYST_EMERALD ItemtransformrecipeSubIngredientWeaponGemType = "amethyst-emerald"
	ItemtransformrecipeSubIngredientWeaponGemType_AMETHYST_DIAMOND ItemtransformrecipeSubIngredientWeaponGemType = "amethyst-diamond"
	ItemtransformrecipeSubIngredientWeaponGemType_EMERALD_DIAMOND ItemtransformrecipeSubIngredientWeaponGemType = "emerald-diamond"
	ItemtransformrecipeSubIngredientWeaponGemType_AQUAMARINE_DIAMOND ItemtransformrecipeSubIngredientWeaponGemType = "aquamarine-diamond"
	ItemtransformrecipeSubIngredientWeaponGemType_AMBER_DIAMOND ItemtransformrecipeSubIngredientWeaponGemType = "amber-diamond"
	ItemtransformrecipeSubIngredientWeaponGemType_OBSIDIAN_GARNET ItemtransformrecipeSubIngredientWeaponGemType = "obsidian-garnet"
	ItemtransformrecipeSubIngredientWeaponGemType_CORUNDUM_WHITE ItemtransformrecipeSubIngredientWeaponGemType = "corundum-white"
	ItemtransformrecipeSubIngredientWeaponGemType_CORUNDUM_BLACK ItemtransformrecipeSubIngredientWeaponGemType = "corundum-black"
	ItemtransformrecipeSubIngredientWeaponGemType_CORUNDUM_PINK ItemtransformrecipeSubIngredientWeaponGemType = "corundum-pink"
	ItemtransformrecipeSubIngredientWeaponGemType_CORUNDUM_YELLOW ItemtransformrecipeSubIngredientWeaponGemType = "corundum-yellow"
	ItemtransformrecipeSubIngredientWeaponGemType_CORUNDUM_BLUEGREEN ItemtransformrecipeSubIngredientWeaponGemType = "corundum-bluegreen"
	ItemtransformrecipeSubIngredientWeaponGemType_CORUNDUM_BLUE ItemtransformrecipeSubIngredientWeaponGemType = "corundum-blue"
	ItemtransformrecipeSubIngredientWeaponGemType_CORUNDUM_AQUAMARINE ItemtransformrecipeSubIngredientWeaponGemType = "corundum-aquamarine"
	ItemtransformrecipeSubIngredientWeaponGemType_CORUNDUM_AMBER ItemtransformrecipeSubIngredientWeaponGemType = "corundum-amber"
	ItemtransformrecipeSubIngredientWeaponGemType_CORUNDUM_RUBY ItemtransformrecipeSubIngredientWeaponGemType = "corundum-ruby"
	ItemtransformrecipeSubIngredientWeaponGemType_CORUNDUM_AMETHYST ItemtransformrecipeSubIngredientWeaponGemType = "corundum-amethyst"
	ItemtransformrecipeSubIngredientWeaponGemType_CORUNDUM_JADE ItemtransformrecipeSubIngredientWeaponGemType = "corundum-jade"
	ItemtransformrecipeSubIngredientWeaponGemType_AQUAMARINE_AMBER ItemtransformrecipeSubIngredientWeaponGemType = "aquamarine-amber"
)

func (t *ItemtransformrecipeSubIngredientWeaponGemType) UnmarshalText(text []byte) error {
	*t = ItemtransformrecipeSubIngredientWeaponGemType(string(text))
	return nil
}


// ItemtransformrecipeUpperCategory 枚举类型定义
type ItemtransformrecipeUpperCategory string

const (
	ItemtransformrecipeUpperCategory_NONE ItemtransformrecipeUpperCategory = "none"
	ItemtransformrecipeUpperCategory_GENERAL ItemtransformrecipeUpperCategory = "general"
	ItemtransformrecipeUpperCategory_WEAPON_GEM ItemtransformrecipeUpperCategory = "weapon-gem"
	ItemtransformrecipeUpperCategory_PET_GEM ItemtransformrecipeUpperCategory = "pet-gem"
	ItemtransformrecipeUpperCategory_EVENT ItemtransformrecipeUpperCategory = "event"
)

func (t *ItemtransformrecipeUpperCategory) UnmarshalText(text []byte) error {
	*t = ItemtransformrecipeUpperCategory(string(text))
	return nil
}


// ItemtransformrecipeCategory 枚举类型定义
type ItemtransformrecipeCategory string

const (
	ItemtransformrecipeCategory_NONE ItemtransformrecipeCategory = "none"
	ItemtransformrecipeCategory_EVENT ItemtransformrecipeCategory = "event"
	ItemtransformrecipeCategory_MATERIAL ItemtransformrecipeCategory = "material"
	ItemtransformrecipeCategory_COSTUME ItemtransformrecipeCategory = "costume"
	ItemtransformrecipeCategory_WEAPON ItemtransformrecipeCategory = "weapon"
	ItemtransformrecipeCategory_LEGENDARY_WEAPON ItemtransformrecipeCategory = "legendary-weapon"
	ItemtransformrecipeCategory_ACCESSORY ItemtransformrecipeCategory = "accessory"
	ItemtransformrecipeCategory_WEAPON_GEM_ADDER ItemtransformrecipeCategory = "weapon-gem-adder"
	ItemtransformrecipeCategory_WEAPON_GEM2 ItemtransformrecipeCategory = "weapon-gem2"
	ItemtransformrecipeCategory_PIECE ItemtransformrecipeCategory = "piece"
	ItemtransformrecipeCategory_PURIFICATION ItemtransformrecipeCategory = "purification"
	ItemtransformrecipeCategory_SPECIAL ItemtransformrecipeCategory = "special"
	ItemtransformrecipeCategory_PET ItemtransformrecipeCategory = "pet"
	ItemtransformrecipeCategory_PET_LEGEND ItemtransformrecipeCategory = "pet-legend"
	ItemtransformrecipeCategory_PET_CHANGE ItemtransformrecipeCategory = "pet-change"
	ItemtransformrecipeCategory_TAIJI_GEM ItemtransformrecipeCategory = "taiji-gem"
	ItemtransformrecipeCategory_DIVISION ItemtransformrecipeCategory = "division"
	ItemtransformrecipeCategory_WEAPON_ENCHANT_GEM ItemtransformrecipeCategory = "weapon-enchant-gem"
	ItemtransformrecipeCategory_SEWING ItemtransformrecipeCategory = "sewing"
	ItemtransformrecipeCategory_WEAPON_TRANSFORM ItemtransformrecipeCategory = "weapon-transform"
	ItemtransformrecipeCategory_ACCESSORY_TRANSFORM ItemtransformrecipeCategory = "accessory-transform"
	ItemtransformrecipeCategory_EQUIP_GEM ItemtransformrecipeCategory = "equip-gem"
	ItemtransformrecipeCategory_CARD ItemtransformrecipeCategory = "card"
	ItemtransformrecipeCategory_SPIRIT ItemtransformrecipeCategory = "spirit"
	ItemtransformrecipeCategory_ETC ItemtransformrecipeCategory = "etc"
	ItemtransformrecipeCategory_PET_GEM ItemtransformrecipeCategory = "pet-gem"
	ItemtransformrecipeCategory_COMMON_1 ItemtransformrecipeCategory = "common-1"
	ItemtransformrecipeCategory_COMMON_2 ItemtransformrecipeCategory = "common-2"
	ItemtransformrecipeCategory_COMMON_3 ItemtransformrecipeCategory = "common-3"
	ItemtransformrecipeCategory_COMMON_4 ItemtransformrecipeCategory = "common-4"
	ItemtransformrecipeCategory_COMMON_5 ItemtransformrecipeCategory = "common-5"
)

func (t *ItemtransformrecipeCategory) UnmarshalText(text []byte) error {
	*t = ItemtransformrecipeCategory(string(text))
	return nil
}


// ItemtransformrecipeWarning 枚举类型定义
type ItemtransformrecipeWarning string

const (
	ItemtransformrecipeWarning_NONE ItemtransformrecipeWarning = "none"
	ItemtransformrecipeWarning_FAIL ItemtransformrecipeWarning = "fail"
	ItemtransformrecipeWarning_STUCK ItemtransformrecipeWarning = "stuck"
	ItemtransformrecipeWarning_GEMSLOTRESET ItemtransformrecipeWarning = "gemslotreset"
	ItemtransformrecipeWarning_FAIL_GEMSLOTRESET ItemtransformrecipeWarning = "fail-gemslotreset"
	ItemtransformrecipeWarning_STUCK_GEMSLOTRESET ItemtransformrecipeWarning = "stuck-gemslotreset"
	ItemtransformrecipeWarning_CHANGE ItemtransformrecipeWarning = "change"
	ItemtransformrecipeWarning_LOWER ItemtransformrecipeWarning = "lower"
	ItemtransformrecipeWarning_LOWER_GEMSLOTRESET ItemtransformrecipeWarning = "lower-gemslotreset"
	ItemtransformrecipeWarning_PARTIALFAIL ItemtransformrecipeWarning = "partialfail"
	ItemtransformrecipeWarning_TRADEIMPOSSIBLE ItemtransformrecipeWarning = "tradeimpossible"
	ItemtransformrecipeWarning_DELETE_PARTICLE ItemtransformrecipeWarning = "delete-particle"
	ItemtransformrecipeWarning_DELETE_DESIGN ItemtransformrecipeWarning = "delete-design"
	ItemtransformrecipeWarning_SPIRITRESET ItemtransformrecipeWarning = "spiritreset"
	ItemtransformrecipeWarning_FAIL_SPIRITRESET ItemtransformrecipeWarning = "fail-spiritreset"
	ItemtransformrecipeWarning_GEMSLOTRESET_SPIRITRESET ItemtransformrecipeWarning = "gemslotreset-spiritreset"
	ItemtransformrecipeWarning_FAIL_GEMSLOTRESET_SPIRITRESET ItemtransformrecipeWarning = "fail-gemslotreset-spiritreset"
	ItemtransformrecipeWarning_LOWER_SPIRITRESET ItemtransformrecipeWarning = "lower-spiritreset"
	ItemtransformrecipeWarning_LOWER_GEMSLOTRESET_SPIRITRESET ItemtransformrecipeWarning = "lower-gemslotreset-spiritreset"
	ItemtransformrecipeWarning_PARTIALFAIL_SPIRITRESET ItemtransformrecipeWarning = "partialfail-spiritreset"
	ItemtransformrecipeWarning_CANNOT_DIVISION ItemtransformrecipeWarning = "cannot-division"
	ItemtransformrecipeWarning_FAIL_CANNOT_DIVISION ItemtransformrecipeWarning = "fail-cannot-division"
)

func (t *ItemtransformrecipeWarning) UnmarshalText(text []byte) error {
	*t = ItemtransformrecipeWarning(string(text))
	return nil
}


// ItemtransformrecipeRecipeSeries 枚举类型定义
type ItemtransformrecipeRecipeSeries string

const (
	ItemtransformrecipeRecipeSeries_NONE ItemtransformrecipeRecipeSeries = "none"
	ItemtransformrecipeRecipeSeries_NORMAL_1 ItemtransformrecipeRecipeSeries = "normal-1"
	ItemtransformrecipeRecipeSeries_NORMAL_2 ItemtransformrecipeRecipeSeries = "normal-2"
	ItemtransformrecipeRecipeSeries_NORMAL_3 ItemtransformrecipeRecipeSeries = "normal-3"
	ItemtransformrecipeRecipeSeries_NORMAL_4 ItemtransformrecipeRecipeSeries = "normal-4"
	ItemtransformrecipeRecipeSeries_NORMAL_5 ItemtransformrecipeRecipeSeries = "normal-5"
	ItemtransformrecipeRecipeSeries_NORMAL_6 ItemtransformrecipeRecipeSeries = "normal-6"
	ItemtransformrecipeRecipeSeries_NORMAL_7 ItemtransformrecipeRecipeSeries = "normal-7"
	ItemtransformrecipeRecipeSeries_NORMAL_8 ItemtransformrecipeRecipeSeries = "normal-8"
	ItemtransformrecipeRecipeSeries_NORMAL_9 ItemtransformrecipeRecipeSeries = "normal-9"
	ItemtransformrecipeRecipeSeries_NORMAL_11 ItemtransformrecipeRecipeSeries = "normal-11"
	ItemtransformrecipeRecipeSeries_NORMAL_12 ItemtransformrecipeRecipeSeries = "normal-12"
	ItemtransformrecipeRecipeSeries_NORMAL_13 ItemtransformrecipeRecipeSeries = "normal-13"
	ItemtransformrecipeRecipeSeries_NORMAL_14 ItemtransformrecipeRecipeSeries = "normal-14"
	ItemtransformrecipeRecipeSeries_NORMAL_15 ItemtransformrecipeRecipeSeries = "normal-15"
	ItemtransformrecipeRecipeSeries_NORMAL_16 ItemtransformrecipeRecipeSeries = "normal-16"
	ItemtransformrecipeRecipeSeries_NORMAL_17 ItemtransformrecipeRecipeSeries = "normal-17"
	ItemtransformrecipeRecipeSeries_NORMAL_18 ItemtransformrecipeRecipeSeries = "normal-18"
	ItemtransformrecipeRecipeSeries_NORMAL_19 ItemtransformrecipeRecipeSeries = "normal-19"
	ItemtransformrecipeRecipeSeries_NORMAL_20 ItemtransformrecipeRecipeSeries = "normal-20"
	ItemtransformrecipeRecipeSeries_BM_1 ItemtransformrecipeRecipeSeries = "bm-1"
	ItemtransformrecipeRecipeSeries_BM_2 ItemtransformrecipeRecipeSeries = "bm-2"
	ItemtransformrecipeRecipeSeries_BM_3 ItemtransformrecipeRecipeSeries = "bm-3"
	ItemtransformrecipeRecipeSeries_BM_4 ItemtransformrecipeRecipeSeries = "bm-4"
	ItemtransformrecipeRecipeSeries_BM_5 ItemtransformrecipeRecipeSeries = "bm-5"
	ItemtransformrecipeRecipeSeries_BM_6 ItemtransformrecipeRecipeSeries = "bm-6"
	ItemtransformrecipeRecipeSeries_BM_7 ItemtransformrecipeRecipeSeries = "bm-7"
	ItemtransformrecipeRecipeSeries_BM_8 ItemtransformrecipeRecipeSeries = "bm-8"
	ItemtransformrecipeRecipeSeries_BM_9 ItemtransformrecipeRecipeSeries = "bm-9"
	ItemtransformrecipeRecipeSeries_BM_11 ItemtransformrecipeRecipeSeries = "bm-11"
	ItemtransformrecipeRecipeSeries_BM_12 ItemtransformrecipeRecipeSeries = "bm-12"
	ItemtransformrecipeRecipeSeries_BM_13 ItemtransformrecipeRecipeSeries = "bm-13"
	ItemtransformrecipeRecipeSeries_BM_14 ItemtransformrecipeRecipeSeries = "bm-14"
	ItemtransformrecipeRecipeSeries_BM_15 ItemtransformrecipeRecipeSeries = "bm-15"
	ItemtransformrecipeRecipeSeries_BM_16 ItemtransformrecipeRecipeSeries = "bm-16"
	ItemtransformrecipeRecipeSeries_BM_17 ItemtransformrecipeRecipeSeries = "bm-17"
	ItemtransformrecipeRecipeSeries_BM_18 ItemtransformrecipeRecipeSeries = "bm-18"
	ItemtransformrecipeRecipeSeries_BM_19 ItemtransformrecipeRecipeSeries = "bm-19"
	ItemtransformrecipeRecipeSeries_BM_20 ItemtransformrecipeRecipeSeries = "bm-20"
)

func (t *ItemtransformrecipeRecipeSeries) UnmarshalText(text []byte) error {
	*t = ItemtransformrecipeRecipeSeries(string(text))
	return nil
}

