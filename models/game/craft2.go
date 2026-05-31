package game

import (
	"bnszs-data/models"
)

// Craft2 模型
type Craft2 struct {
	models.Record
	Category                 Craft2Category `bns:"category;key:true;required:true;max:0" json:"category" xml:"category,attr"`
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
func (Craft2) TableName() string {
	return "Craft2Data.xml"
}

// 指定版本
func (Craft2) TableVersion() string {
	return "0.1"
}


// Craft2Category 枚举类型定义
type Craft2Category string

const (
	Craft2Category_NONE Craft2Category = "none"
	Craft2Category_PRODUCTION_TYPE_1 Craft2Category = "production-type-1"
	Craft2Category_PRODUCTION_TYPE_2 Craft2Category = "production-type-2"
	Craft2Category_PRODUCTION_TYPE_3 Craft2Category = "production-type-3"
	Craft2Category_PRODUCTION_TYPE_4 Craft2Category = "production-type-4"
	Craft2Category_PRODUCTION_TYPE_5 Craft2Category = "production-type-5"
	Craft2Category_PRODUCTION_TYPE_6 Craft2Category = "production-type-6"
	Craft2Category_PRODUCTION_TYPE_7 Craft2Category = "production-type-7"
	Craft2Category_GATHERING_TYPE_1 Craft2Category = "gathering-type-1"
	Craft2Category_GATHERING_TYPE_2 Craft2Category = "gathering-type-2"
	Craft2Category_GATHERING_TYPE_3 Craft2Category = "gathering-type-3"
	Craft2Category_GATHERING_TYPE_4 Craft2Category = "gathering-type-4"
	Craft2Category_GATHERING_TYPE_5 Craft2Category = "gathering-type-5"
	Craft2Category_GATHERING_TYPE_6 Craft2Category = "gathering-type-6"
	Craft2Category_GATHERING_TYPE_7 Craft2Category = "gathering-type-7"
)

func (t *Craft2Category) UnmarshalText(text []byte) error {
	*t = Craft2Category(string(text))
	return nil
}

