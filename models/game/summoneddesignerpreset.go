package game

import (
	"bnszs-data/models"
)

// Summoneddesignerpreset 模型
type Summoneddesignerpreset struct {
	models.Record
	Alias        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Index        int32 `bns:"index;key:true;required:true;min:1" json:"index" xml:"index,attr"`
	Race         models.RaceSeq `bns:"race;key:true;max:0;default:race-none" json:"race" xml:"race,attr"`
	IconTexture  string `bns:"icon-texture;max:0" json:"icon-texture" xml:"icon-texture,attr"`
	IconIndex    int16 `bns:"icon-index;min:-32768;max:32767;default:0" json:"icon-index" xml:"icon-index,attr"`
	Face         int8 `bns:"face;required:true;min:1;max:50" json:"face" xml:"face,attr"`
	Body         int8 `bns:"body;required:true;min:1;max:50" json:"body" xml:"body,attr"`
	EyeColor     int8 `bns:"eye-color;required:true;min:1;max:50" json:"eye-color" xml:"eye-color,attr"`
	Eye          int8 `bns:"eye;required:true;min:1;max:50" json:"eye" xml:"eye,attr"`
	BodyColor    int8 `bns:"body-color;required:true;min:1;max:50" json:"body-color" xml:"body-color,attr"`
	BodyShape    int8 `bns:"body-shape;required:true;min:1;max:50" json:"body-shape" xml:"body-shape,attr"`
	Decal        int8 `bns:"decal;required:true;min:1;max:50" json:"decal" xml:"decal,attr"`
}

// 指定表名
func (Summoneddesignerpreset) TableName() string {
	return "SummoneddesignerpresetData.xml"
}

// 指定版本
func (Summoneddesignerpreset) TableVersion() string {
	return "0.3"
}

