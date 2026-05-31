package game

import (
	"bnszs-data/models"
)

// Customizingpreset 模型
type Customizingpreset struct {
	models.Record
	Race         models.RaceSeq `bns:"race;key:true;required:true;max:0" json:"race" xml:"race,attr"`
	Sex          models.SexSeq `bns:"sex;key:true;required:true;max:0" json:"sex" xml:"sex,attr"`
	PartType     CustomizingpresetPartType `bns:"part-type;key:true;required:true;max:0" json:"part-type" xml:"part-type,attr"`
	PartValue    int8 `bns:"part-value;key:true;required:true;min:1;max:72" json:"part-value" xml:"part-value,attr"`
	IconTexture  string `bns:"icon-texture;max:0" json:"icon-texture" xml:"icon-texture,attr"`
	IconIndex    int16 `bns:"icon-index;min:-32768;max:32767;default:0" json:"icon-index" xml:"icon-index,attr"`
	Param8       []int8 `bns:"param8;repeat:96;min:-128;max:127;default:-128" json:"param8" xml:"param8,attr"`
	Desc         string `bns:"desc;max:0" json:"desc" xml:"desc,attr"`
}

// 指定表名
func (Customizingpreset) TableName() string {
	return "CustomizingpresetData.xml"
}

// 指定版本
func (Customizingpreset) TableVersion() string {
	return "0.8"
}


// CustomizingpresetPartType 枚举类型定义
type CustomizingpresetPartType string

const (
	CustomizingpresetPartType_NONE CustomizingpresetPartType = "none"
	CustomizingpresetPartType_FACE CustomizingpresetPartType = "face"
	CustomizingpresetPartType_BODY CustomizingpresetPartType = "body"
	CustomizingpresetPartType_BEARD CustomizingpresetPartType = "beard"
)

func (t *CustomizingpresetPartType) UnmarshalText(text []byte) error {
	*t = CustomizingpresetPartType(string(text))
	return nil
}

