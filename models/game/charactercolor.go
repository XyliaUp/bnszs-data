package game

import (
	"bnszs-data/models"
)

// Charactercolor 模型
type Charactercolor struct {
	models.Record
	Id           int16 `bns:"id;key:true;required:true;min:-32768;max:32767" json:"id" xml:"id,attr"`
	TypeColor    CharactercolorTypeColor `bns:"type-color;key:true;required:true;max:0" json:"type-color" xml:"type-color,attr"`
	Race         models.RaceSeq `bns:"race;key:true;required:true;max:0" json:"race" xml:"race,attr"`
	Sex          models.SexSeq `bns:"sex;key:true;required:true;max:0" json:"sex" xml:"sex,attr"`
	Alias        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	DataVersion  int16 `bns:"data-version;min:-32768;max:32767;default:1" json:"data-version" xml:"data-version,attr"`
	Name         string `bns:"name;max:50" json:"name" xml:"name,attr"`
	Description  string `bns:"description;max:50" json:"description" xml:"description,attr"`
	Color        []models.FColor `bns:"color;repeat:10;max:0;default:0,0,0" json:"color" xml:"color,attr"`
}

// 指定表名
func (Charactercolor) TableName() string {
	return "CharactercolorData.xml"
}

// 指定版本
func (Charactercolor) TableVersion() string {
	return "0.10"
}


// CharactercolorTypeColor 枚举类型定义
type CharactercolorTypeColor string

const (
	CharactercolorTypeColor_EYE_SCLERA_COLOR CharactercolorTypeColor = "eye-sclera-color"
	CharactercolorTypeColor_EYE2_IRIS_COLOR CharactercolorTypeColor = "eye2-iris-color"
	CharactercolorTypeColor_EYEBROW_COLOR CharactercolorTypeColor = "eyebrow-color"
	CharactercolorTypeColor_HAIR_COLOR CharactercolorTypeColor = "hair-color"
	CharactercolorTypeColor_SKIN_COLOR CharactercolorTypeColor = "skin-color"
	CharactercolorTypeColor_LIP_COLOR CharactercolorTypeColor = "lip-color"
	CharactercolorTypeColor_EYELINE_COLOR CharactercolorTypeColor = "eyeline-color"
	CharactercolorTypeColor_EYESHADOW_COLOR CharactercolorTypeColor = "eyeshadow-color"
	CharactercolorTypeColor_BLUSHER_COLOR CharactercolorTypeColor = "blusher-color"
)

func (t *CharactercolorTypeColor) UnmarshalText(text []byte) error {
	*t = CharactercolorTypeColor(string(text))
	return nil
}

