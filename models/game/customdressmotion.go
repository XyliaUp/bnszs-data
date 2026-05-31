package game

import (
	"bnszs-data/models"
)

// Customdressmotion 模型
type Customdressmotion struct {
	models.Record
	Order        int32 `bns:"order;key:true;required:true;min:1;max:72" json:"order" xml:"order,attr"`
	Race         models.RaceSeq `bns:"race;key:true;required:true;max:0" json:"race" xml:"race,attr"`
	Sex          models.SexSeq `bns:"sex;key:true;required:true;max:0" json:"sex" xml:"sex,attr"`
	Sequence     string `bns:"sequence;max:50" json:"sequence" xml:"sequence,attr"`
	IconTexture  string `bns:"icon-texture;max:0" json:"icon-texture" xml:"icon-texture,attr"`
	IconIndex    int16 `bns:"icon-index;min:-32768;max:32767;default:0" json:"icon-index" xml:"icon-index,attr"`
}

// 指定表名
func (Customdressmotion) TableName() string {
	return "CustomdressmotionData.xml"
}

// 指定版本
func (Customdressmotion) TableVersion() string {
	return "0.2"
}

