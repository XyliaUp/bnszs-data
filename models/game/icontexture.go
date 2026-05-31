package game

import (
	"bnszs-data/models"
)

// Icontexture 模型
type Icontexture struct {
	models.Record
	Alias          string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	IconTexture    string `bns:"icon-texture;required:true;max:256" json:"icon-texture" xml:"icon-texture,attr"`
	IconWidth      int16 `bns:"icon-width;required:true;min:16;max:256" json:"icon-width" xml:"icon-width,attr"`
	IconHeight     int16 `bns:"icon-height;required:true;min:16;max:256" json:"icon-height" xml:"icon-height,attr"`
	TextureWidth   int16 `bns:"texture-width;required:true;min:16;max:2048" json:"texture-width" xml:"texture-width,attr"`
	TextureHeight  int16 `bns:"texture-height;required:true;min:16;max:2048" json:"texture-height" xml:"texture-height,attr"`
}

// 指定表名
func (Icontexture) TableName() string {
	return "IcontextureData.xml"
}

// 指定版本
func (Icontexture) TableVersion() string {
	return "0.8"
}

