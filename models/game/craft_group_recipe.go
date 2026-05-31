package game

import (
	"bnszs-data/models"
)

// CraftGroupRecipe 模型
type CraftGroupRecipe struct {
	models.Record
	Alias                    string `bns:"alias;required:true;max:50" json:"alias" xml:"alias,attr"`
	GroupItem                string `bns:"group-item;required:true;max:0;default:null" json:"group-item" xml:"group-item,attr"`
	CraftUnionType           CraftGroupRecipeCraftUnionType `bns:"craft-union-type;required:true;max:0" json:"craft-union-type" xml:"craft-union-type,attr"`
	CraftUnionSubType        CraftGroupRecipeCraftUnionSubType `bns:"craft-union-sub-type;required:true;max:0" json:"craft-union-sub-type" xml:"craft-union-sub-type,attr"`
	DisplayIndex             int16 `bns:"display-index;max:32767;default:0" json:"display-index" xml:"display-index,attr"`
	RequiredCraftExp         int16 `bns:"required-craft-exp;max:32767;default:0" json:"required-craft-exp" xml:"required-craft-exp,attr"`
	RequiredCompletionQuest  string `bns:"required-completion-quest;max:0" json:"required-completion-quest" xml:"required-completion-quest,attr"`
}

// 指定表名
func (CraftGroupRecipe) TableName() string {
	return "CraftGroupRecipeData.xml"
}

// 指定版本
func (CraftGroupRecipe) TableVersion() string {
	return "0.4"
}


// CraftGroupRecipeCraftUnionType 枚举类型定义
type CraftGroupRecipeCraftUnionType string

const (
	CraftGroupRecipeCraftUnionType_NONE CraftGroupRecipeCraftUnionType = "none"
	CraftGroupRecipeCraftUnionType_PRODUCTION_TYPE_1 CraftGroupRecipeCraftUnionType = "production-type-1"
	CraftGroupRecipeCraftUnionType_PRODUCTION_TYPE_2 CraftGroupRecipeCraftUnionType = "production-type-2"
	CraftGroupRecipeCraftUnionType_PRODUCTION_TYPE_3 CraftGroupRecipeCraftUnionType = "production-type-3"
	CraftGroupRecipeCraftUnionType_PRODUCTION_TYPE_4 CraftGroupRecipeCraftUnionType = "production-type-4"
	CraftGroupRecipeCraftUnionType_PRODUCTION_TYPE_5 CraftGroupRecipeCraftUnionType = "production-type-5"
	CraftGroupRecipeCraftUnionType_PRODUCTION_TYPE_6 CraftGroupRecipeCraftUnionType = "production-type-6"
	CraftGroupRecipeCraftUnionType_PRODUCTION_TYPE_7 CraftGroupRecipeCraftUnionType = "production-type-7"
	CraftGroupRecipeCraftUnionType_GATHERING_TYPE_1 CraftGroupRecipeCraftUnionType = "gathering-type-1"
	CraftGroupRecipeCraftUnionType_GATHERING_TYPE_2 CraftGroupRecipeCraftUnionType = "gathering-type-2"
	CraftGroupRecipeCraftUnionType_GATHERING_TYPE_3 CraftGroupRecipeCraftUnionType = "gathering-type-3"
	CraftGroupRecipeCraftUnionType_GATHERING_TYPE_4 CraftGroupRecipeCraftUnionType = "gathering-type-4"
	CraftGroupRecipeCraftUnionType_GATHERING_TYPE_5 CraftGroupRecipeCraftUnionType = "gathering-type-5"
	CraftGroupRecipeCraftUnionType_GATHERING_TYPE_6 CraftGroupRecipeCraftUnionType = "gathering-type-6"
	CraftGroupRecipeCraftUnionType_GATHERING_TYPE_7 CraftGroupRecipeCraftUnionType = "gathering-type-7"
)

func (t *CraftGroupRecipeCraftUnionType) UnmarshalText(text []byte) error {
	*t = CraftGroupRecipeCraftUnionType(string(text))
	return nil
}


// CraftGroupRecipeCraftUnionSubType 枚举类型定义
type CraftGroupRecipeCraftUnionSubType string

const (
	CraftGroupRecipeCraftUnionSubType_NONE CraftGroupRecipeCraftUnionSubType = "none"
	CraftGroupRecipeCraftUnionSubType_GATHERING CraftGroupRecipeCraftUnionSubType = "gathering"
	CraftGroupRecipeCraftUnionSubType_PRODUCTION_NORMAL CraftGroupRecipeCraftUnionSubType = "production-normal"
	CraftGroupRecipeCraftUnionSubType_PRODUCTION_TRANSACTION CraftGroupRecipeCraftUnionSubType = "production-transaction"
	CraftGroupRecipeCraftUnionSubType_PRODUCTION_EXPERT CraftGroupRecipeCraftUnionSubType = "production-expert"
)

func (t *CraftGroupRecipeCraftUnionSubType) UnmarshalText(text []byte) error {
	*t = CraftGroupRecipeCraftUnionSubType(string(text))
	return nil
}

