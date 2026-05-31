package game

import (
	"bnszs-data/models"
)

// Customizingdesignerpreset 模型
type Customizingdesignerpreset struct {
	models.Record
	Index        int32 `bns:"index;key:true;required:true;min:1;max:72" json:"index" xml:"index,attr"`
	Race         models.RaceSeq `bns:"race;key:true;required:true;max:0" json:"race" xml:"race,attr"`
	Sex          models.SexSeq `bns:"sex;key:true;required:true;max:0" json:"sex" xml:"sex,attr"`
	IconTexture  string `bns:"icon-texture;max:0" json:"icon-texture" xml:"icon-texture,attr"`
	IconIndex    int16 `bns:"icon-index;min:-32768;max:32767;default:0" json:"icon-index" xml:"icon-index,attr"`
	Param8       []int8 `bns:"param8;required:true;repeat:96;min:-128;max:127" json:"param8" xml:"param8,attr"`
	Desc         string `bns:"desc;max:0" json:"desc" xml:"desc,attr"`
}

// 指定表名
func (Customizingdesignerpreset) TableName() string {
	return "CustomizingdesignerpresetData.xml"
}

// 指定版本
func (Customizingdesignerpreset) TableVersion() string {
	return "0.7"
}

