package game

import (
	"bnszs-data/models"
)

// MarketCategory3Group 模型
type MarketCategory3Group struct {
	models.Record
	Alias                   string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Visible                 bool `bns:"visible;max:0;default:0" json:"visible" xml:"visible,attr"`
	MarketCategory3         MarketCategory3GroupMarketCategory3 `bns:"market-category-3;repeat:10;max:1000;default:none" json:"market-category-3" xml:"market-category-3,attr"`
	AddtionalFilteringType  MarketCategory3GroupAddtionalFilteringType `bns:"addtional-filtering-type;max:0;default:none" json:"addtional-filtering-type" xml:"addtional-filtering-type,attr"`
	Name2                   string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
}

// 指定表名
func (MarketCategory3Group) TableName() string {
	return "MarketCategory3GroupData.xml"
}

// 指定版本
func (MarketCategory3Group) TableVersion() string {
	return "1.2"
}


// MarketCategory3GroupMarketCategory3 枚举类型定义
type MarketCategory3GroupMarketCategory3 string

const (
	MarketCategory3GroupMarketCategory3_NONE MarketCategory3GroupMarketCategory3 = "none"
	MarketCategory3GroupMarketCategory3_SWORD MarketCategory3GroupMarketCategory3 = "sword"
	MarketCategory3GroupMarketCategory3_GAUNTLET MarketCategory3GroupMarketCategory3 = "gauntlet"
	MarketCategory3GroupMarketCategory3_AXE MarketCategory3GroupMarketCategory3 = "axe"
	MarketCategory3GroupMarketCategory3_STAFF MarketCategory3GroupMarketCategory3 = "staff"
	MarketCategory3GroupMarketCategory3_AURA_BANGLE MarketCategory3GroupMarketCategory3 = "aura-bangle"
	MarketCategory3GroupMarketCategory3_DAGGER MarketCategory3GroupMarketCategory3 = "dagger"
	MarketCategory3GroupMarketCategory3_GAM1 MarketCategory3GroupMarketCategory3 = "gam1"
	MarketCategory3GroupMarketCategory3_GAN2 MarketCategory3GroupMarketCategory3 = "gan2"
	MarketCategory3GroupMarketCategory3_JIN3 MarketCategory3GroupMarketCategory3 = "jin3"
	MarketCategory3GroupMarketCategory3_SON4 MarketCategory3GroupMarketCategory3 = "son4"
	MarketCategory3GroupMarketCategory3_RI5 MarketCategory3GroupMarketCategory3 = "ri5"
	MarketCategory3GroupMarketCategory3_GON6 MarketCategory3GroupMarketCategory3 = "gon6"
	MarketCategory3GroupMarketCategory3_TAE7 MarketCategory3GroupMarketCategory3 = "tae7"
	MarketCategory3GroupMarketCategory3_GEON8 MarketCategory3GroupMarketCategory3 = "geon8"
	MarketCategory3GroupMarketCategory3_GREAT_SWORD MarketCategory3GroupMarketCategory3 = "great-sword"
	MarketCategory3GroupMarketCategory3_RING MarketCategory3GroupMarketCategory3 = "ring"
	MarketCategory3GroupMarketCategory3_EARRING MarketCategory3GroupMarketCategory3 = "earring"
	MarketCategory3GroupMarketCategory3_NECKLACE MarketCategory3GroupMarketCategory3 = "necklace"
	MarketCategory3GroupMarketCategory3_COSTUME MarketCategory3GroupMarketCategory3 = "costume"
	MarketCategory3GroupMarketCategory3_HEAD_ATTACH MarketCategory3GroupMarketCategory3 = "head-attach"
	MarketCategory3GroupMarketCategory3_FACE_ATTACH MarketCategory3GroupMarketCategory3 = "face-attach"
	MarketCategory3GroupMarketCategory3_COSTUME_ATTACH MarketCategory3GroupMarketCategory3 = "costume-attach"
	MarketCategory3GroupMarketCategory3_SUMMONED_PET_COSTUME MarketCategory3GroupMarketCategory3 = "summoned-pet-costume"
	MarketCategory3GroupMarketCategory3_SUMMONED_PET_HAT MarketCategory3GroupMarketCategory3 = "summoned-pet-hat"
	MarketCategory3GroupMarketCategory3_SUMMONED_PET_ATTACH MarketCategory3GroupMarketCategory3 = "summoned-pet-attach"
	MarketCategory3GroupMarketCategory3_RUBY MarketCategory3GroupMarketCategory3 = "ruby"
	MarketCategory3GroupMarketCategory3_TOPAZ MarketCategory3GroupMarketCategory3 = "topaz"
	MarketCategory3GroupMarketCategory3_SAPPHIRE MarketCategory3GroupMarketCategory3 = "sapphire"
	MarketCategory3GroupMarketCategory3_JADE MarketCategory3GroupMarketCategory3 = "jade"
	MarketCategory3GroupMarketCategory3_AMETHYST MarketCategory3GroupMarketCategory3 = "amethyst"
	MarketCategory3GroupMarketCategory3_EMERALD MarketCategory3GroupMarketCategory3 = "emerald"
	MarketCategory3GroupMarketCategory3_DIAMOND MarketCategory3GroupMarketCategory3 = "diamond"
	MarketCategory3GroupMarketCategory3_REGENERATE_POTION MarketCategory3GroupMarketCategory3 = "regenerate-potion"
	MarketCategory3GroupMarketCategory3_HEAL_POTION MarketCategory3GroupMarketCategory3 = "heal-potion"
	MarketCategory3GroupMarketCategory3_SECRET_POTION MarketCategory3GroupMarketCategory3 = "secret-potion"
	MarketCategory3GroupMarketCategory3_DETOX_POTION MarketCategory3GroupMarketCategory3 = "detox-potion"
	MarketCategory3GroupMarketCategory3_LYN_SWORD MarketCategory3GroupMarketCategory3 = "lyn-sword"
	MarketCategory3GroupMarketCategory3_WARLOCK_DAGGER MarketCategory3GroupMarketCategory3 = "warlock-dagger"
	MarketCategory3GroupMarketCategory3_SOUL_FIGHTER_GAUNTLET MarketCategory3GroupMarketCategory3 = "soul-fighter-gauntlet"
	MarketCategory3GroupMarketCategory3_GUN MarketCategory3GroupMarketCategory3 = "gun"
	MarketCategory3GroupMarketCategory3_COOK MarketCategory3GroupMarketCategory3 = "cook"
	MarketCategory3GroupMarketCategory3_ALCOHOL MarketCategory3GroupMarketCategory3 = "alcohol"
	MarketCategory3GroupMarketCategory3_NORMAL_REPAIR_TOOL MarketCategory3GroupMarketCategory3 = "normal-repair-tool"
	MarketCategory3GroupMarketCategory3_URGENCY_REPAIR_TOOL MarketCategory3GroupMarketCategory3 = "urgency-repair-tool"
	MarketCategory3GroupMarketCategory3_UNSEAL_TALISMAN MarketCategory3GroupMarketCategory3 = "unseal-talisman"
	MarketCategory3GroupMarketCategory3_REVIVE_TALISMAN MarketCategory3GroupMarketCategory3 = "revive-talisman"
	MarketCategory3GroupMarketCategory3_ESCAPE_TALISMAN MarketCategory3GroupMarketCategory3 = "escape-talisman"
	MarketCategory3GroupMarketCategory3_FEED_GEM MarketCategory3GroupMarketCategory3 = "feed-gem"
	MarketCategory3GroupMarketCategory3_WEAPON_GEM_ETC MarketCategory3GroupMarketCategory3 = "weapon-gem-etc"
	MarketCategory3GroupMarketCategory3_LONG_BOW MarketCategory3GroupMarketCategory3 = "long-bow"
	MarketCategory3GroupMarketCategory3_MAGIC_POTION MarketCategory3GroupMarketCategory3 = "magic-potion"
	MarketCategory3GroupMarketCategory3_KEY MarketCategory3GroupMarketCategory3 = "key"
	MarketCategory3GroupMarketCategory3_HWAN_DAN MarketCategory3GroupMarketCategory3 = "hwan-dan"
	MarketCategory3GroupMarketCategory3_EXP_COOK MarketCategory3GroupMarketCategory3 = "exp-cook"
	MarketCategory3GroupMarketCategory3_WEAPON_GEM_MAKE MarketCategory3GroupMarketCategory3 = "weapon-gem-make"
	MarketCategory3GroupMarketCategory3_FESTIVAL_TOOL MarketCategory3GroupMarketCategory3 = "festival-tool"
	MarketCategory3GroupMarketCategory3_SUNDRY_ITEM MarketCategory3GroupMarketCategory3 = "sundry-item"
	MarketCategory3GroupMarketCategory3_RESET_TALISMAN MarketCategory3GroupMarketCategory3 = "reset-talisman"
	MarketCategory3GroupMarketCategory3_PARTY_REVIVE_TALISMAN MarketCategory3GroupMarketCategory3 = "party-revive-talisman"
	MarketCategory3GroupMarketCategory3_WEAPON_MAKER MarketCategory3GroupMarketCategory3 = "weapon-maker"
	MarketCategory3GroupMarketCategory3_TALIS_MAKER MarketCategory3GroupMarketCategory3 = "talis-maker"
	MarketCategory3GroupMarketCategory3_EQUIP_GEM_MAKER MarketCategory3GroupMarketCategory3 = "equip-gem-maker"
	MarketCategory3GroupMarketCategory3_ACCESSORY_MAKER MarketCategory3GroupMarketCategory3 = "accessory-maker"
	MarketCategory3GroupMarketCategory3_MEDICINE_MAKER MarketCategory3GroupMarketCategory3 = "medicine-maker"
	MarketCategory3GroupMarketCategory3_FOOD_MAKER MarketCategory3GroupMarketCategory3 = "food-maker"
	MarketCategory3GroupMarketCategory3_GROWTH_TALISMAN MarketCategory3GroupMarketCategory3 = "growth-talisman"
	MarketCategory3GroupMarketCategory3_BUILD_UP_TALISMAN MarketCategory3GroupMarketCategory3 = "build-up-talisman"
	MarketCategory3GroupMarketCategory3_VALUABLES MarketCategory3GroupMarketCategory3 = "valuables"
	MarketCategory3GroupMarketCategory3_WEALTH MarketCategory3GroupMarketCategory3 = "wealth"
	MarketCategory3GroupMarketCategory3_GROWTH_MATERIAL MarketCategory3GroupMarketCategory3 = "growth-material"
	MarketCategory3GroupMarketCategory3_HOLY_MATERIAL MarketCategory3GroupMarketCategory3 = "holy-material"
	MarketCategory3GroupMarketCategory3_COMMON_MAKER MarketCategory3GroupMarketCategory3 = "common-maker"
	MarketCategory3GroupMarketCategory3_SPECIAL_MATERIAL MarketCategory3GroupMarketCategory3 = "special-material"
	MarketCategory3GroupMarketCategory3_HYPERMOVE_MATERIAL MarketCategory3GroupMarketCategory3 = "hypermove-material"
	MarketCategory3GroupMarketCategory3_NORMAL_MATERIAL MarketCategory3GroupMarketCategory3 = "normal-material"
	MarketCategory3GroupMarketCategory3_PRODUCTION_MATERIAL MarketCategory3GroupMarketCategory3 = "production-material"
	MarketCategory3GroupMarketCategory3_CLOTH MarketCategory3GroupMarketCategory3 = "cloth"
	MarketCategory3GroupMarketCategory3_OBSIDIAN MarketCategory3GroupMarketCategory3 = "obsidian"
	MarketCategory3GroupMarketCategory3_AMBER MarketCategory3GroupMarketCategory3 = "amber"
	MarketCategory3GroupMarketCategory3_GARNET MarketCategory3GroupMarketCategory3 = "garnet"
	MarketCategory3GroupMarketCategory3_AQUAMARINE MarketCategory3GroupMarketCategory3 = "aquamarine"
	MarketCategory3GroupMarketCategory3_BELT MarketCategory3GroupMarketCategory3 = "belt"
	MarketCategory3GroupMarketCategory3_BRACELET MarketCategory3GroupMarketCategory3 = "bracelet"
	MarketCategory3GroupMarketCategory3_SEAL_TALISMAN MarketCategory3GroupMarketCategory3 = "seal-talisman"
	MarketCategory3GroupMarketCategory3_DRESS_DESIGN MarketCategory3GroupMarketCategory3 = "dress-design"
	MarketCategory3GroupMarketCategory3_FISHING_GOODS MarketCategory3GroupMarketCategory3 = "fishing-goods"
	MarketCategory3GroupMarketCategory3_BADGE_1 MarketCategory3GroupMarketCategory3 = "badge-1"
	MarketCategory3GroupMarketCategory3_WEAPON_GEM_GUARDIAN MarketCategory3GroupMarketCategory3 = "weapon-gem-guardian"
	MarketCategory3GroupMarketCategory3_SPEAR MarketCategory3GroupMarketCategory3 = "spear"
	MarketCategory3GroupMarketCategory3_ORB MarketCategory3GroupMarketCategory3 = "orb"
	MarketCategory3GroupMarketCategory3_RUBY_DIAMOND MarketCategory3GroupMarketCategory3 = "ruby-diamond"
	MarketCategory3GroupMarketCategory3_VEHICLE MarketCategory3GroupMarketCategory3 = "vehicle"
	MarketCategory3GroupMarketCategory3_CARD MarketCategory3GroupMarketCategory3 = "card"
	MarketCategory3GroupMarketCategory3_DUAL_BLADE MarketCategory3GroupMarketCategory3 = "dual-blade"
	MarketCategory3GroupMarketCategory3_GLYPH MarketCategory3GroupMarketCategory3 = "glyph"
	MarketCategory3GroupMarketCategory3_TOPAZ_DIAMOND MarketCategory3GroupMarketCategory3 = "topaz-diamond"
	MarketCategory3GroupMarketCategory3_NORMAL_STATE_APPEARANCE MarketCategory3GroupMarketCategory3 = "normal-state-appearance"
	MarketCategory3GroupMarketCategory3_IDLE_STATE_APPEARANCE MarketCategory3GroupMarketCategory3 = "idle-state-appearance"
	MarketCategory3GroupMarketCategory3_CHATTING_SYMBOL MarketCategory3GroupMarketCategory3 = "chatting-symbol"
	MarketCategory3GroupMarketCategory3_SAPPHIRE_DIAMOND MarketCategory3GroupMarketCategory3 = "sapphire-diamond"
	MarketCategory3GroupMarketCategory3_PORTRAIT_APPEARANCE MarketCategory3GroupMarketCategory3 = "portrait-appearance"
	MarketCategory3GroupMarketCategory3_HYPERMOVE_APPEARANCE MarketCategory3GroupMarketCategory3 = "hypermove-appearance"
	MarketCategory3GroupMarketCategory3_JADE_DIAMOND MarketCategory3GroupMarketCategory3 = "jade-diamond"
	MarketCategory3GroupMarketCategory3_ACCESSORY_STONE MarketCategory3GroupMarketCategory3 = "accessory-stone"
	MarketCategory3GroupMarketCategory3_AMETHYST_DIAMOND MarketCategory3GroupMarketCategory3 = "amethyst-diamond"
	MarketCategory3GroupMarketCategory3_EMERALD_DIAMOND MarketCategory3GroupMarketCategory3 = "emerald-diamond"
	MarketCategory3GroupMarketCategory3_SOUL MarketCategory3GroupMarketCategory3 = "soul"
	MarketCategory3GroupMarketCategory3_SOUL_2 MarketCategory3GroupMarketCategory3 = "soul-2"
	MarketCategory3GroupMarketCategory3_GLOVES MarketCategory3GroupMarketCategory3 = "gloves"
	MarketCategory3GroupMarketCategory3_PET_1 MarketCategory3GroupMarketCategory3 = "pet-1"
	MarketCategory3GroupMarketCategory3_NOVA MarketCategory3GroupMarketCategory3 = "nova"
	MarketCategory3GroupMarketCategory3_COLOR_MATERIAL MarketCategory3GroupMarketCategory3 = "color-material"
	MarketCategory3GroupMarketCategory3_RUNE_1 MarketCategory3GroupMarketCategory3 = "rune-1"
	MarketCategory3GroupMarketCategory3_RUNE_2 MarketCategory3GroupMarketCategory3 = "rune-2"
	MarketCategory3GroupMarketCategory3_AQUAMARINE_DIAMOND MarketCategory3GroupMarketCategory3 = "aquamarine-diamond"
	MarketCategory3GroupMarketCategory3_PATTERN MarketCategory3GroupMarketCategory3 = "pattern"
	MarketCategory3GroupMarketCategory3_NORMAL_COIN MarketCategory3GroupMarketCategory3 = "normal-coin"
	MarketCategory3GroupMarketCategory3_SKILL_TAKE_DEED MarketCategory3GroupMarketCategory3 = "skill-take-deed"
	MarketCategory3GroupMarketCategory3_NORMAL_DEED MarketCategory3GroupMarketCategory3 = "normal-deed"
	MarketCategory3GroupMarketCategory3_QUEST_START MarketCategory3GroupMarketCategory3 = "quest-start"
	MarketCategory3GroupMarketCategory3_CHACK_ITEM MarketCategory3GroupMarketCategory3 = "chack-item"
	MarketCategory3GroupMarketCategory3_NORMAL_ETC_BOX MarketCategory3GroupMarketCategory3 = "normal-etc-box"
	MarketCategory3GroupMarketCategory3_SKILL_STONE_1 MarketCategory3GroupMarketCategory3 = "skill-stone-1"
	MarketCategory3GroupMarketCategory3_SKILL_STONE_2 MarketCategory3GroupMarketCategory3 = "skill-stone-2"
	MarketCategory3GroupMarketCategory3_AMBER_DIAMOND MarketCategory3GroupMarketCategory3 = "amber-diamond"
	MarketCategory3GroupMarketCategory3_OBSIDIAN_GARNET MarketCategory3GroupMarketCategory3 = "obsidian-garnet"
	MarketCategory3GroupMarketCategory3_NAME_PLATE_APPEARANCE MarketCategory3GroupMarketCategory3 = "name-plate-appearance"
	MarketCategory3GroupMarketCategory3_SPEECH_BUBBLE_APPEARANCE MarketCategory3GroupMarketCategory3 = "speech-bubble-appearance"
	MarketCategory3GroupMarketCategory3_INSTRUMENT MarketCategory3GroupMarketCategory3 = "instrument"
	MarketCategory3GroupMarketCategory3_AQUAMARINE_AMBER MarketCategory3GroupMarketCategory3 = "aquamarine-amber"
	MarketCategory3GroupMarketCategory3_TALK_SOCIAL MarketCategory3GroupMarketCategory3 = "talk-social"
	MarketCategory3GroupMarketCategory3_RELIC_1 MarketCategory3GroupMarketCategory3 = "relic-1"
	MarketCategory3GroupMarketCategory3_STAR_STONE MarketCategory3GroupMarketCategory3 = "star-stone"
	MarketCategory3GroupMarketCategory3_WEAPON_SOUL_GEM MarketCategory3GroupMarketCategory3 = "weapon-soul-gem"
	MarketCategory3GroupMarketCategory3_VOUCHER MarketCategory3GroupMarketCategory3 = "voucher"
	MarketCategory3GroupMarketCategory3_ARMLET_1 MarketCategory3GroupMarketCategory3 = "armlet-1"
	MarketCategory3GroupMarketCategory3_ARMLET_2 MarketCategory3GroupMarketCategory3 = "armlet-2"
	MarketCategory3GroupMarketCategory3_SKILL_TRAIN_BY_ITEM_EXTRACT MarketCategory3GroupMarketCategory3 = "skill-train-by-item-extract"
	MarketCategory3GroupMarketCategory3_GOLD MarketCategory3GroupMarketCategory3 = "gold"
	MarketCategory3GroupMarketCategory3_SPIRIT MarketCategory3GroupMarketCategory3 = "spirit"
	MarketCategory3GroupMarketCategory3_SKILL_TRAIN_BY_ITEM_EXTRACT_NECK MarketCategory3GroupMarketCategory3 = "skill-train-by-item-extract-neck"
	MarketCategory3GroupMarketCategory3_SKILL_TRAIN_BY_ITEM_EXTRACT_FINGER MarketCategory3GroupMarketCategory3 = "skill-train-by-item-extract-finger"
	MarketCategory3GroupMarketCategory3_SKILL_TRAIN_BY_ITEM_EXTRACT_EAR MarketCategory3GroupMarketCategory3 = "skill-train-by-item-extract-ear"
	MarketCategory3GroupMarketCategory3_SKILL_TRAIN_BY_ITEM_EXTRACT_WRIST MarketCategory3GroupMarketCategory3 = "skill-train-by-item-extract-wrist"
	MarketCategory3GroupMarketCategory3_SKILL_TRAIN_BY_ITEM_EXTRACT_WAIST MarketCategory3GroupMarketCategory3 = "skill-train-by-item-extract-waist"
	MarketCategory3GroupMarketCategory3_SKILL_TRAIN_BY_ITEM_EXTRACT_GLOVES MarketCategory3GroupMarketCategory3 = "skill-train-by-item-extract-gloves"
)

func (t *MarketCategory3GroupMarketCategory3) UnmarshalText(text []byte) error {
	*t = MarketCategory3GroupMarketCategory3(string(text))
	return nil
}


// MarketCategory3GroupAddtionalFilteringType 枚举类型定义
type MarketCategory3GroupAddtionalFilteringType string

const (
	MarketCategory3GroupAddtionalFilteringType_NONE MarketCategory3GroupAddtionalFilteringType = "none"
)

func (t *MarketCategory3GroupAddtionalFilteringType) UnmarshalText(text []byte) error {
	*t = MarketCategory3GroupAddtionalFilteringType(string(text))
	return nil
}

