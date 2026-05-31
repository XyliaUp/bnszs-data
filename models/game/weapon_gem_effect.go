package game

import (
	"bnszs-data/models"
)

// WeaponGemEffect 模型
type WeaponGemEffect struct {
	models.Record
	Level          int8 `bns:"level;key:true;required:true;min:-128;max:127" json:"level" xml:"level,attr"`
	WeaponGemType  WeaponGemEffectWeaponGemType `bns:"weapon-gem-type;key:true;required:true;max:0" json:"weapon-gem-type" xml:"weapon-gem-type,attr"`
	WeaponType     WeaponGemEffectWeaponType `bns:"weapon-type;key:true;required:true;max:0" json:"weapon-type" xml:"weapon-type,attr"`
	EffectShow     string `bns:"effect-show;max:80" json:"effect-show" xml:"effect-show,attr"`
	EffectColor    models.IColor `bns:"effect-color;max:255;default:255,255,255" json:"effect-color" xml:"effect-color,attr"`
}

// 指定表名
func (WeaponGemEffect) TableName() string {
	return "WeaponGemEffectData.xml"
}

// 指定版本
func (WeaponGemEffect) TableVersion() string {
	return "0.2"
}


// WeaponGemEffectWeaponGemType 枚举类型定义
type WeaponGemEffectWeaponGemType string

const (
	WeaponGemEffectWeaponGemType_NONE WeaponGemEffectWeaponGemType = "none"
	WeaponGemEffectWeaponGemType_RUBY WeaponGemEffectWeaponGemType = "ruby"
	WeaponGemEffectWeaponGemType_TOPAZ WeaponGemEffectWeaponGemType = "topaz"
	WeaponGemEffectWeaponGemType_SAPPHIRE WeaponGemEffectWeaponGemType = "sapphire"
	WeaponGemEffectWeaponGemType_JADE WeaponGemEffectWeaponGemType = "jade"
	WeaponGemEffectWeaponGemType_AMETHYST WeaponGemEffectWeaponGemType = "amethyst"
	WeaponGemEffectWeaponGemType_EMERALD WeaponGemEffectWeaponGemType = "emerald"
	WeaponGemEffectWeaponGemType_DIAMOND WeaponGemEffectWeaponGemType = "diamond"
	WeaponGemEffectWeaponGemType_OBSIDIAN WeaponGemEffectWeaponGemType = "obsidian"
	WeaponGemEffectWeaponGemType_AMBER WeaponGemEffectWeaponGemType = "amber"
	WeaponGemEffectWeaponGemType_GARNET WeaponGemEffectWeaponGemType = "garnet"
	WeaponGemEffectWeaponGemType_AQUAMARINE WeaponGemEffectWeaponGemType = "aquamarine"
	WeaponGemEffectWeaponGemType_RUBY_TOPAZ WeaponGemEffectWeaponGemType = "ruby-topaz"
	WeaponGemEffectWeaponGemType_RUBY_SAPPHIRE WeaponGemEffectWeaponGemType = "ruby-sapphire"
	WeaponGemEffectWeaponGemType_RUBY_JADE WeaponGemEffectWeaponGemType = "ruby-jade"
	WeaponGemEffectWeaponGemType_RUBY_AMETHYST WeaponGemEffectWeaponGemType = "ruby-amethyst"
	WeaponGemEffectWeaponGemType_RUBY_EMERALD WeaponGemEffectWeaponGemType = "ruby-emerald"
	WeaponGemEffectWeaponGemType_RUBY_DIAMOND WeaponGemEffectWeaponGemType = "ruby-diamond"
	WeaponGemEffectWeaponGemType_TOPAZ_SAPPHIRE WeaponGemEffectWeaponGemType = "topaz-sapphire"
	WeaponGemEffectWeaponGemType_TOPAZ_JADE WeaponGemEffectWeaponGemType = "topaz-jade"
	WeaponGemEffectWeaponGemType_TOPAZ_AMETHYST WeaponGemEffectWeaponGemType = "topaz-amethyst"
	WeaponGemEffectWeaponGemType_TOPAZ_EMERALD WeaponGemEffectWeaponGemType = "topaz-emerald"
	WeaponGemEffectWeaponGemType_TOPAZ_DIAMOND WeaponGemEffectWeaponGemType = "topaz-diamond"
	WeaponGemEffectWeaponGemType_SAPPHIRE_JADE WeaponGemEffectWeaponGemType = "sapphire-jade"
	WeaponGemEffectWeaponGemType_SAPPHIRE_AMETHYST WeaponGemEffectWeaponGemType = "sapphire-amethyst"
	WeaponGemEffectWeaponGemType_SAPPHIRE_EMERALD WeaponGemEffectWeaponGemType = "sapphire-emerald"
	WeaponGemEffectWeaponGemType_SAPPHIRE_DIAMOND WeaponGemEffectWeaponGemType = "sapphire-diamond"
	WeaponGemEffectWeaponGemType_JADE_AMETHYST WeaponGemEffectWeaponGemType = "jade-amethyst"
	WeaponGemEffectWeaponGemType_JADE_EMERALD WeaponGemEffectWeaponGemType = "jade-emerald"
	WeaponGemEffectWeaponGemType_JADE_DIAMOND WeaponGemEffectWeaponGemType = "jade-diamond"
	WeaponGemEffectWeaponGemType_AMETHYST_EMERALD WeaponGemEffectWeaponGemType = "amethyst-emerald"
	WeaponGemEffectWeaponGemType_AMETHYST_DIAMOND WeaponGemEffectWeaponGemType = "amethyst-diamond"
	WeaponGemEffectWeaponGemType_EMERALD_DIAMOND WeaponGemEffectWeaponGemType = "emerald-diamond"
	WeaponGemEffectWeaponGemType_AQUAMARINE_DIAMOND WeaponGemEffectWeaponGemType = "aquamarine-diamond"
	WeaponGemEffectWeaponGemType_AMBER_DIAMOND WeaponGemEffectWeaponGemType = "amber-diamond"
	WeaponGemEffectWeaponGemType_OBSIDIAN_GARNET WeaponGemEffectWeaponGemType = "obsidian-garnet"
	WeaponGemEffectWeaponGemType_CORUNDUM_WHITE WeaponGemEffectWeaponGemType = "corundum-white"
	WeaponGemEffectWeaponGemType_CORUNDUM_BLACK WeaponGemEffectWeaponGemType = "corundum-black"
	WeaponGemEffectWeaponGemType_CORUNDUM_PINK WeaponGemEffectWeaponGemType = "corundum-pink"
	WeaponGemEffectWeaponGemType_CORUNDUM_YELLOW WeaponGemEffectWeaponGemType = "corundum-yellow"
	WeaponGemEffectWeaponGemType_CORUNDUM_BLUEGREEN WeaponGemEffectWeaponGemType = "corundum-bluegreen"
	WeaponGemEffectWeaponGemType_CORUNDUM_BLUE WeaponGemEffectWeaponGemType = "corundum-blue"
	WeaponGemEffectWeaponGemType_CORUNDUM_AQUAMARINE WeaponGemEffectWeaponGemType = "corundum-aquamarine"
	WeaponGemEffectWeaponGemType_CORUNDUM_AMBER WeaponGemEffectWeaponGemType = "corundum-amber"
	WeaponGemEffectWeaponGemType_CORUNDUM_RUBY WeaponGemEffectWeaponGemType = "corundum-ruby"
	WeaponGemEffectWeaponGemType_CORUNDUM_AMETHYST WeaponGemEffectWeaponGemType = "corundum-amethyst"
	WeaponGemEffectWeaponGemType_CORUNDUM_JADE WeaponGemEffectWeaponGemType = "corundum-jade"
	WeaponGemEffectWeaponGemType_AQUAMARINE_AMBER WeaponGemEffectWeaponGemType = "aquamarine-amber"
)

func (t *WeaponGemEffectWeaponGemType) UnmarshalText(text []byte) error {
	*t = WeaponGemEffectWeaponGemType(string(text))
	return nil
}


// WeaponGemEffectWeaponType 枚举类型定义
type WeaponGemEffectWeaponType string

const (
	WeaponGemEffectWeaponType_NONE WeaponGemEffectWeaponType = "none"
	WeaponGemEffectWeaponType_BARE_HAND WeaponGemEffectWeaponType = "bare-hand"
	WeaponGemEffectWeaponType_SWORD WeaponGemEffectWeaponType = "sword"
	WeaponGemEffectWeaponType_GAUNTLET WeaponGemEffectWeaponType = "gauntlet"
	WeaponGemEffectWeaponType_AURA_BANGLE WeaponGemEffectWeaponType = "aura-bangle"
	WeaponGemEffectWeaponType_PISTOL WeaponGemEffectWeaponType = "pistol"
	WeaponGemEffectWeaponType_RIFLE WeaponGemEffectWeaponType = "rifle"
	WeaponGemEffectWeaponType_TWO_HANDED_AXE WeaponGemEffectWeaponType = "two-handed-axe"
	WeaponGemEffectWeaponType_BOW WeaponGemEffectWeaponType = "bow"
	WeaponGemEffectWeaponType_STAFF WeaponGemEffectWeaponType = "staff"
	WeaponGemEffectWeaponType_DAGGER WeaponGemEffectWeaponType = "dagger"
	WeaponGemEffectWeaponType_PET_1 WeaponGemEffectWeaponType = "pet-1"
	WeaponGemEffectWeaponType_PET_2 WeaponGemEffectWeaponType = "pet-2"
	WeaponGemEffectWeaponType_GUN WeaponGemEffectWeaponType = "gun"
	WeaponGemEffectWeaponType_GREAT_SWORD WeaponGemEffectWeaponType = "great-sword"
	WeaponGemEffectWeaponType_LONG_BOW WeaponGemEffectWeaponType = "long-bow"
	WeaponGemEffectWeaponType_SPEAR WeaponGemEffectWeaponType = "spear"
	WeaponGemEffectWeaponType_ORB WeaponGemEffectWeaponType = "orb"
	WeaponGemEffectWeaponType_DUAL_BLADE WeaponGemEffectWeaponType = "dual-blade"
	WeaponGemEffectWeaponType_INSTRUMENT WeaponGemEffectWeaponType = "instrument"
)

func (t *WeaponGemEffectWeaponType) UnmarshalText(text []byte) error {
	*t = WeaponGemEffectWeaponType(string(text))
	return nil
}

