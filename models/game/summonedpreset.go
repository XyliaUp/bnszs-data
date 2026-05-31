package game

import (
	"bnszs-data/models"
)

// Summonedpreset 模型
type Summonedpreset struct {
	models.Record
	Race         models.RaceSeq `bns:"race;key:true;required:true;max:0" json:"race" xml:"race,attr"`
	PartType     SummonedpresetPartType `bns:"part-type;key:true;required:true;max:0" json:"part-type" xml:"part-type,attr"`
	PartValue    int8 `bns:"part-value;key:true;required:true;min:1;max:50" json:"part-value" xml:"part-value,attr"`
	Alias        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Price        int32 `bns:"price;default:0" json:"price" xml:"price,attr"`
	IconTexture  string `bns:"icon-texture;max:0" json:"icon-texture" xml:"icon-texture,attr"`
	IconIndex    int16 `bns:"icon-index;min:-32768;max:32767;default:0" json:"icon-index" xml:"icon-index,attr"`
	Desc         string `bns:"desc;max:0" json:"desc" xml:"desc,attr"`
	Param8       []int8 `bns:"param8;repeat:96;min:-128;max:127;default:-128" json:"param8" xml:"param8,attr"`
}

// 指定表名
func (Summonedpreset) TableName() string {
	return "SummonedpresetData.xml"
}

// 指定版本
func (Summonedpreset) TableVersion() string {
	return "0.4"
}


// SummonedpresetPartType 枚举类型定义
type SummonedpresetPartType string

const (
	SummonedpresetPartType_NONE SummonedpresetPartType = "none"
	SummonedpresetPartType_FACE SummonedpresetPartType = "face"
	SummonedpresetPartType_BODY SummonedpresetPartType = "body"
	SummonedpresetPartType_EYE_COLOR SummonedpresetPartType = "eye-color"
	SummonedpresetPartType_EYE SummonedpresetPartType = "eye"
	SummonedpresetPartType_BODY_COLOR SummonedpresetPartType = "body-color"
	SummonedpresetPartType_BODY_SHAPE SummonedpresetPartType = "body-shape"
	SummonedpresetPartType_DECAL SummonedpresetPartType = "decal"
)

func (t *SummonedpresetPartType) UnmarshalText(text []byte) error {
	*t = SummonedpresetPartType(string(text))
	return nil
}

