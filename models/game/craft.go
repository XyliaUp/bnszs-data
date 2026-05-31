package game

import (
	"bnszs-data/models"
)

// Craft 模型
type Craft struct {
	models.Record
	Category                 CraftCategory `bns:"category;key:true;required:true;max:0" json:"category" xml:"category,attr"`
	Name                     string `bns:"name;max:0" json:"name" xml:"name,attr"`
	IconTexture              string `bns:"icon-texture;max:0" json:"icon-texture" xml:"icon-texture,attr"`
	IconIndex                int16 `bns:"icon-index;min:-32768;max:32767;default:0" json:"icon-index" xml:"icon-index,attr"`
	NoneSelectedIconTexture  string `bns:"none-selected-icon-texture;max:0" json:"none-selected-icon-texture" xml:"none-selected-icon-texture,attr"`
	NoneSelectedIconIndex    int16 `bns:"none-selected-icon-index;min:-32768;max:32767;default:0" json:"none-selected-icon-index" xml:"none-selected-icon-index,attr"`
	JoinMsg                  string `bns:"join-msg;max:0" json:"join-msg" xml:"join-msg,attr"`
	LevelUpMsg               string `bns:"level-up-msg;max:0" json:"level-up-msg" xml:"level-up-msg,attr"`
	MaxLevelMsg              string `bns:"max-level-msg;max:0" json:"max-level-msg" xml:"max-level-msg,attr"`
	NeedExpForLevel          []int32 `bns:"need-exp-for-level;repeat:100;min:-2147483647;default:-1" json:"need-exp-for-level" xml:"need-exp-for-level,attr"`
}

// 指定表名
func (Craft) TableName() string {
	return "CraftData.xml"
}

// 指定版本
func (Craft) TableVersion() string {
	return "0.5"
}


// CraftCategory 枚举类型定义
type CraftCategory string

const (
	CraftCategory_NONE CraftCategory = "none"
	CraftCategory_PRODUCTION_TYPE_1 CraftCategory = "production-type-1"
	CraftCategory_PRODUCTION_TYPE_2 CraftCategory = "production-type-2"
	CraftCategory_PRODUCTION_TYPE_3 CraftCategory = "production-type-3"
	CraftCategory_PRODUCTION_TYPE_4 CraftCategory = "production-type-4"
	CraftCategory_PRODUCTION_TYPE_5 CraftCategory = "production-type-5"
	CraftCategory_PRODUCTION_TYPE_6 CraftCategory = "production-type-6"
	CraftCategory_PRODUCTION_TYPE_7 CraftCategory = "production-type-7"
	CraftCategory_GATHERING_TYPE_1 CraftCategory = "gathering-type-1"
	CraftCategory_GATHERING_TYPE_2 CraftCategory = "gathering-type-2"
	CraftCategory_GATHERING_TYPE_3 CraftCategory = "gathering-type-3"
	CraftCategory_GATHERING_TYPE_4 CraftCategory = "gathering-type-4"
	CraftCategory_GATHERING_TYPE_5 CraftCategory = "gathering-type-5"
	CraftCategory_GATHERING_TYPE_6 CraftCategory = "gathering-type-6"
	CraftCategory_GATHERING_TYPE_7 CraftCategory = "gathering-type-7"
)

func (t *CraftCategory) UnmarshalText(text []byte) error {
	*t = CraftCategory(string(text))
	return nil
}

