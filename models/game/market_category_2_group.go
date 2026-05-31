package game

import (
	"bnszs-data/models"
)

// MarketCategory2Group 模型
type MarketCategory2Group struct {
	models.Record
	Id                                   int32 `bns:"id;key:true;required:true;min:-2147483647" json:"id" xml:"id,attr"`
	SortNo                               int32 `bns:"sort-no;min:-2147483647;default:0" json:"sort-no" xml:"sort-no,attr"`
	Visible                              bool `bns:"visible;max:0;default:0" json:"visible" xml:"visible,attr"`
	Name2                                string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	MarketCategory2GroupFavorite         MarketCategory2GroupFavorite `bns:"favorite" json:"favorite" xml:"favorite"`
	MarketCategory2GroupWorldBoss        MarketCategory2GroupWorldBoss `bns:"world-boss" json:"world-boss" xml:"world-boss"`
	MarketCategory2GroupMarketCategory2  MarketCategory2GroupMarketCategory2 `bns:"market-category-2" json:"market-category-2" xml:"market-category-2"`
}

// 指定表名
func (MarketCategory2Group) TableName() string {
	return "MarketCategory2GroupData.xml"
}

// 指定版本
func (MarketCategory2Group) TableVersion() string {
	return "0.3"
}


// MarketCategory2GroupFavorite 子结构
type MarketCategory2GroupFavorite struct {
}

// MarketCategory2GroupWorldBoss 子结构
type MarketCategory2GroupWorldBoss struct {
}

// MarketCategory2GroupMarketCategory2 子结构
type MarketCategory2GroupMarketCategory2 struct {
	MarketCategory2       MarketCategory2GroupMarketCategory2MarketCategory2 `bns:"market-category-2;max:0;default:none" json:"market-category-2" xml:"market-category-2,attr"`
	MarketCategory3Group  []string `bns:"market-category-3-group;repeat:15;max:0" json:"market-category-3-group" xml:"market-category-3-group,attr"`
}

// MarketCategory2GroupMarketCategory2MarketCategory2 枚举类型定义
type MarketCategory2GroupMarketCategory2MarketCategory2 string

const (
	MarketCategory2GroupMarketCategory2MarketCategory2_NONE MarketCategory2GroupMarketCategory2MarketCategory2 = "none"
	MarketCategory2GroupMarketCategory2MarketCategory2_WEAPON MarketCategory2GroupMarketCategory2MarketCategory2 = "weapon"
	MarketCategory2GroupMarketCategory2MarketCategory2_EQUIP_GEM MarketCategory2GroupMarketCategory2MarketCategory2 = "equip-gem"
	MarketCategory2GroupMarketCategory2MarketCategory2_ACCESSORY MarketCategory2GroupMarketCategory2MarketCategory2 = "accessory"
	MarketCategory2GroupMarketCategory2MarketCategory2_DRESS MarketCategory2GroupMarketCategory2MarketCategory2 = "dress"
	MarketCategory2GroupMarketCategory2MarketCategory2_WEAPON_GEM MarketCategory2GroupMarketCategory2MarketCategory2 = "weapon-gem"
	MarketCategory2GroupMarketCategory2MarketCategory2_MEDICINE MarketCategory2GroupMarketCategory2MarketCategory2 = "medicine"
	MarketCategory2GroupMarketCategory2MarketCategory2_FOOD MarketCategory2GroupMarketCategory2MarketCategory2 = "food"
	MarketCategory2GroupMarketCategory2MarketCategory2_BUILD_UP_STONE MarketCategory2GroupMarketCategory2MarketCategory2 = "build-up-stone"
	MarketCategory2GroupMarketCategory2MarketCategory2_TALISMAN MarketCategory2GroupMarketCategory2MarketCategory2 = "talisman"
	MarketCategory2GroupMarketCategory2MarketCategory2_TOOL MarketCategory2GroupMarketCategory2MarketCategory2 = "tool"
	MarketCategory2GroupMarketCategory2MarketCategory2_EQUIP_MATERIAL MarketCategory2GroupMarketCategory2MarketCategory2 = "equip-material"
	MarketCategory2GroupMarketCategory2MarketCategory2_UNION_MATERIAL MarketCategory2GroupMarketCategory2MarketCategory2 = "union-material"
	MarketCategory2GroupMarketCategory2MarketCategory2_DRESS_MATERIAL MarketCategory2GroupMarketCategory2MarketCategory2 = "dress-material"
	MarketCategory2GroupMarketCategory2MarketCategory2_ETC_MATERIAL MarketCategory2GroupMarketCategory2MarketCategory2 = "etc-material"
	MarketCategory2GroupMarketCategory2MarketCategory2_COIN MarketCategory2GroupMarketCategory2MarketCategory2 = "coin"
	MarketCategory2GroupMarketCategory2MarketCategory2_DEED MarketCategory2GroupMarketCategory2MarketCategory2 = "deed"
	MarketCategory2GroupMarketCategory2MarketCategory2_QUEST MarketCategory2GroupMarketCategory2MarketCategory2 = "quest"
	MarketCategory2GroupMarketCategory2MarketCategory2_ETC_CHANGE MarketCategory2GroupMarketCategory2MarketCategory2 = "etc-change"
	MarketCategory2GroupMarketCategory2MarketCategory2_ETC_BOX MarketCategory2GroupMarketCategory2MarketCategory2 = "etc-box"
	MarketCategory2GroupMarketCategory2MarketCategory2_BADGE MarketCategory2GroupMarketCategory2MarketCategory2 = "badge"
	MarketCategory2GroupMarketCategory2MarketCategory2_RELIC MarketCategory2GroupMarketCategory2MarketCategory2 = "relic"
	MarketCategory2GroupMarketCategory2MarketCategory2_SKILL_TRAIN_BY_ITEM_EXTRACT MarketCategory2GroupMarketCategory2MarketCategory2 = "skill-train-by-item-extract"
	MarketCategory2GroupMarketCategory2MarketCategory2_GOLD MarketCategory2GroupMarketCategory2MarketCategory2 = "gold"
	MarketCategory2GroupMarketCategory2MarketCategory2_SPIRIT MarketCategory2GroupMarketCategory2MarketCategory2 = "spirit"
)

func (t *MarketCategory2GroupMarketCategory2MarketCategory2) UnmarshalText(text []byte) error {
	*t = MarketCategory2GroupMarketCategory2MarketCategory2(string(text))
	return nil
}

