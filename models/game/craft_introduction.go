package game

import (
	"bnszs-data/models"
)

// CraftIntroduction 模型
type CraftIntroduction struct {
	models.Record
	Category                    CraftIntroductionCategory `bns:"category;key:true;required:true;max:0" json:"category" xml:"category,attr"`
	TitleIcon                   models.Icon `bns:"title-icon;max:32767" json:"title-icon" xml:"title-icon,attr"`
	NormalIcon                  models.Icon `bns:"normal-icon;max:32767" json:"normal-icon" xml:"normal-icon,attr"`
	Slogan                      string `bns:"slogan;max:0" json:"slogan" xml:"slogan,attr"`
	IntroductionDescription     string `bns:"introduction-description;max:0" json:"introduction-description" xml:"introduction-description,attr"`
	AssociatedCraft             CraftIntroductionAssociatedCraft `bns:"associated-craft;repeat:2;max:0;default:none" json:"associated-craft" xml:"associated-craft,attr"`
	RepresentativeProductItem   []string `bns:"representative-product-item;repeat:8;max:0;default:0" json:"representative-product-item" xml:"representative-product-item,attr"`
	RepresentativeProductLabel  []string `bns:"representative-product-label;repeat:8;max:0" json:"representative-product-label" xml:"representative-product-label,attr"`
	SpecialProductItem          []string `bns:"special-product-item;repeat:4;max:0;default:0" json:"special-product-item" xml:"special-product-item,attr"`
	SpecialProductLabel         []string `bns:"special-product-label;repeat:4;max:0" json:"special-product-label" xml:"special-product-label,attr"`
}

// 指定表名
func (CraftIntroduction) TableName() string {
	return "CraftIntroductionData.xml"
}

// 指定版本
func (CraftIntroduction) TableVersion() string {
	return "0.1"
}


// CraftIntroductionCategory 枚举类型定义
type CraftIntroductionCategory string

const (
	CraftIntroductionCategory_NONE CraftIntroductionCategory = "none"
	CraftIntroductionCategory_PRODUCTION_TYPE_1 CraftIntroductionCategory = "production-type-1"
	CraftIntroductionCategory_PRODUCTION_TYPE_2 CraftIntroductionCategory = "production-type-2"
	CraftIntroductionCategory_PRODUCTION_TYPE_3 CraftIntroductionCategory = "production-type-3"
	CraftIntroductionCategory_PRODUCTION_TYPE_4 CraftIntroductionCategory = "production-type-4"
	CraftIntroductionCategory_PRODUCTION_TYPE_5 CraftIntroductionCategory = "production-type-5"
	CraftIntroductionCategory_PRODUCTION_TYPE_6 CraftIntroductionCategory = "production-type-6"
	CraftIntroductionCategory_PRODUCTION_TYPE_7 CraftIntroductionCategory = "production-type-7"
	CraftIntroductionCategory_GATHERING_TYPE_1 CraftIntroductionCategory = "gathering-type-1"
	CraftIntroductionCategory_GATHERING_TYPE_2 CraftIntroductionCategory = "gathering-type-2"
	CraftIntroductionCategory_GATHERING_TYPE_3 CraftIntroductionCategory = "gathering-type-3"
	CraftIntroductionCategory_GATHERING_TYPE_4 CraftIntroductionCategory = "gathering-type-4"
	CraftIntroductionCategory_GATHERING_TYPE_5 CraftIntroductionCategory = "gathering-type-5"
	CraftIntroductionCategory_GATHERING_TYPE_6 CraftIntroductionCategory = "gathering-type-6"
	CraftIntroductionCategory_GATHERING_TYPE_7 CraftIntroductionCategory = "gathering-type-7"
)

func (t *CraftIntroductionCategory) UnmarshalText(text []byte) error {
	*t = CraftIntroductionCategory(string(text))
	return nil
}


// CraftIntroductionAssociatedCraft 枚举类型定义
type CraftIntroductionAssociatedCraft string

const (
	CraftIntroductionAssociatedCraft_NONE CraftIntroductionAssociatedCraft = "none"
	CraftIntroductionAssociatedCraft_PRODUCTION_TYPE_1 CraftIntroductionAssociatedCraft = "production-type-1"
	CraftIntroductionAssociatedCraft_PRODUCTION_TYPE_2 CraftIntroductionAssociatedCraft = "production-type-2"
	CraftIntroductionAssociatedCraft_PRODUCTION_TYPE_3 CraftIntroductionAssociatedCraft = "production-type-3"
	CraftIntroductionAssociatedCraft_PRODUCTION_TYPE_4 CraftIntroductionAssociatedCraft = "production-type-4"
	CraftIntroductionAssociatedCraft_PRODUCTION_TYPE_5 CraftIntroductionAssociatedCraft = "production-type-5"
	CraftIntroductionAssociatedCraft_PRODUCTION_TYPE_6 CraftIntroductionAssociatedCraft = "production-type-6"
	CraftIntroductionAssociatedCraft_PRODUCTION_TYPE_7 CraftIntroductionAssociatedCraft = "production-type-7"
	CraftIntroductionAssociatedCraft_GATHERING_TYPE_1 CraftIntroductionAssociatedCraft = "gathering-type-1"
	CraftIntroductionAssociatedCraft_GATHERING_TYPE_2 CraftIntroductionAssociatedCraft = "gathering-type-2"
	CraftIntroductionAssociatedCraft_GATHERING_TYPE_3 CraftIntroductionAssociatedCraft = "gathering-type-3"
	CraftIntroductionAssociatedCraft_GATHERING_TYPE_4 CraftIntroductionAssociatedCraft = "gathering-type-4"
	CraftIntroductionAssociatedCraft_GATHERING_TYPE_5 CraftIntroductionAssociatedCraft = "gathering-type-5"
	CraftIntroductionAssociatedCraft_GATHERING_TYPE_6 CraftIntroductionAssociatedCraft = "gathering-type-6"
	CraftIntroductionAssociatedCraft_GATHERING_TYPE_7 CraftIntroductionAssociatedCraft = "gathering-type-7"
)

func (t *CraftIntroductionAssociatedCraft) UnmarshalText(text []byte) error {
	*t = CraftIntroductionAssociatedCraft(string(text))
	return nil
}

