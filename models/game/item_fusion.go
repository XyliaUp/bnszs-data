package game

import (
	"bnszs-data/models"
)

// ItemFusion 模型
type ItemFusion struct {
	models.Record
	Alias       string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Category    ItemFusionCategory `bns:"category;key:true;required:true;max:0" json:"category" xml:"category,attr"`
	Score       int32 `bns:"score;key:true;required:true;min:1;max:30000" json:"score" xml:"score,attr"`
	CostGroup   string `bns:"cost-group;max:0" json:"cost-group" xml:"cost-group,attr"`
	ResultItem  []string `bns:"result-item;repeat:80;max:0" json:"result-item" xml:"result-item,attr"`
}

// 指定表名
func (ItemFusion) TableName() string {
	return "ItemFusionData.xml"
}

// 指定版本
func (ItemFusion) TableVersion() string {
	return "0.3"
}


// ItemFusionCategory 枚举类型定义
type ItemFusionCategory string

const (
	ItemFusionCategory_NONE ItemFusionCategory = "none"
	ItemFusionCategory_COSTUME ItemFusionCategory = "costume"
	ItemFusionCategory_HEAD_ATTACH ItemFusionCategory = "head-attach"
	ItemFusionCategory_FACE_ATTACH ItemFusionCategory = "face-attach"
	ItemFusionCategory_COSTUME_ATTACH ItemFusionCategory = "costume-attach"
	ItemFusionCategory_SUMMONED_PET_COSTUME ItemFusionCategory = "summoned-pet-costume"
	ItemFusionCategory_SUMMONED_PET_HAT ItemFusionCategory = "summoned-pet-hat"
	ItemFusionCategory_SUMMONED_PET_ATTACH ItemFusionCategory = "summoned-pet-attach"
	ItemFusionCategory_GAM1 ItemFusionCategory = "gam1"
	ItemFusionCategory_GAN2 ItemFusionCategory = "gan2"
	ItemFusionCategory_JIN3 ItemFusionCategory = "jin3"
	ItemFusionCategory_SON4 ItemFusionCategory = "son4"
	ItemFusionCategory_RI5 ItemFusionCategory = "ri5"
	ItemFusionCategory_GON6 ItemFusionCategory = "gon6"
	ItemFusionCategory_TAE7 ItemFusionCategory = "tae7"
	ItemFusionCategory_GEON8 ItemFusionCategory = "geon8"
	ItemFusionCategory_WEAPON_GEM ItemFusionCategory = "weapon-gem"
	ItemFusionCategory_SWORD ItemFusionCategory = "sword"
	ItemFusionCategory_GAUNTLET ItemFusionCategory = "gauntlet"
	ItemFusionCategory_AURA_BANGLE ItemFusionCategory = "aura-bangle"
	ItemFusionCategory_AXE ItemFusionCategory = "axe"
	ItemFusionCategory_DAGGER ItemFusionCategory = "dagger"
	ItemFusionCategory_STAFF ItemFusionCategory = "staff"
	ItemFusionCategory_LYN_SWORD ItemFusionCategory = "lyn-sword"
	ItemFusionCategory_WARLOCK_DAGGER ItemFusionCategory = "warlock-dagger"
	ItemFusionCategory_SOUL_FIGHTER_GAUNTLET ItemFusionCategory = "soul-fighter-gauntlet"
	ItemFusionCategory_GUN ItemFusionCategory = "gun"
	ItemFusionCategory_LONG_BOW ItemFusionCategory = "long-bow"
	ItemFusionCategory_GREAT_SWORD ItemFusionCategory = "great-sword"
	ItemFusionCategory_ORB ItemFusionCategory = "orb"
	ItemFusionCategory_NECKLACE ItemFusionCategory = "necklace"
	ItemFusionCategory_RING ItemFusionCategory = "ring"
	ItemFusionCategory_EARRING ItemFusionCategory = "earring"
	ItemFusionCategory_BRACELET ItemFusionCategory = "bracelet"
	ItemFusionCategory_BELT ItemFusionCategory = "belt"
	ItemFusionCategory_GLOVES ItemFusionCategory = "gloves"
	ItemFusionCategory_SOUL ItemFusionCategory = "soul"
	ItemFusionCategory_SOUL_2 ItemFusionCategory = "soul-2"
	ItemFusionCategory_NOVA ItemFusionCategory = "nova"
	ItemFusionCategory_PET ItemFusionCategory = "pet"
	ItemFusionCategory_CORUNDUM_WHITE ItemFusionCategory = "corundum-white"
	ItemFusionCategory_CORUNDUM_BLACK ItemFusionCategory = "corundum-black"
	ItemFusionCategory_CORUNDUM_PINK ItemFusionCategory = "corundum-pink"
	ItemFusionCategory_CORUNDUM_YELLOW ItemFusionCategory = "corundum-yellow"
	ItemFusionCategory_CORUNDUM_BLUEGREEN ItemFusionCategory = "corundum-bluegreen"
	ItemFusionCategory_CORUNDUM_BLUE ItemFusionCategory = "corundum-blue"
	ItemFusionCategory_DUAL_BLADE ItemFusionCategory = "dual-blade"
	ItemFusionCategory_INSTRUMENT ItemFusionCategory = "instrument"
)

func (t *ItemFusionCategory) UnmarshalText(text []byte) error {
	*t = ItemFusionCategory(string(text))
	return nil
}

