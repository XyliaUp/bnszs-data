package game

import (
	"bnszs-data/models"
)

// Charactertexture 模型
type Charactertexture struct {
	models.Record
	Id            int16 `bns:"id;key:true;required:true;min:-32768;max:32767" json:"id" xml:"id,attr"`
	TypeTexture   CharactertextureTypeTexture `bns:"type-texture;key:true;required:true;max:0" json:"type-texture" xml:"type-texture,attr"`
	Race          models.RaceSeq `bns:"race;key:true;required:true;max:0" json:"race" xml:"race,attr"`
	Sex           models.SexSeq `bns:"sex;key:true;required:true;max:0" json:"sex" xml:"sex,attr"`
	Alias         string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	DataVersion   int16 `bns:"data-version;min:-32768;max:32767;default:1" json:"data-version" xml:"data-version,attr"`
	Name          string `bns:"name;max:50" json:"name" xml:"name,attr"`
	Description   string `bns:"description;max:50" json:"description" xml:"description,attr"`
	ResourceName  []string `bns:"resource-name;repeat:10;max:256" json:"resource-name" xml:"resource-name,attr"`
}

// 指定表名
func (Charactertexture) TableName() string {
	return "CharactertextureData.xml"
}

// 指定版本
func (Charactertexture) TableVersion() string {
	return "0.20"
}


// CharactertextureTypeTexture 枚举类型定义
type CharactertextureTypeTexture string

const (
	CharactertextureTypeTexture_FACE_IMAGE CharactertextureTypeTexture = "face-image"
	CharactertextureTypeTexture_OLD_IMAGE CharactertextureTypeTexture = "old-image"
	CharactertextureTypeTexture_BEARD_IMAGE CharactertextureTypeTexture = "beard-image"
	CharactertextureTypeTexture_EYEBROW_IMAGE CharactertextureTypeTexture = "eyebrow-image"
	CharactertextureTypeTexture_DECAL_IMAGE CharactertextureTypeTexture = "decal-image"
	CharactertextureTypeTexture_MASK_IMAGE CharactertextureTypeTexture = "mask-image"
	CharactertextureTypeTexture_EYE_IMAGE CharactertextureTypeTexture = "eye-image"
	CharactertextureTypeTexture_MESHBEARD_IMAGE CharactertextureTypeTexture = "meshbeard-image"
)

func (t *CharactertextureTypeTexture) UnmarshalText(text []byte) error {
	*t = CharactertextureTypeTexture(string(text))
	return nil
}

