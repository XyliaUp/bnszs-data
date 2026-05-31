package game

import (
	"bnszs-data/models"
)

// Terrain 模型
type Terrain struct {
	models.Record
	Id                    int16 `bns:"id;key:true;required:true;min:-32768;max:32767" json:"id" xml:"id,attr"`
	Alias                 string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	UmapName              string `bns:"umap-name;required:true;max:50" json:"umap-name" xml:"umap-name,attr"`
	TerrainStartX         int16 `bns:"terrain-start-x;required:true;min:-32000;max:31999" json:"terrain-start-x" xml:"terrain-start-x,attr"`
	TerrainStartY         int16 `bns:"terrain-start-y;required:true;min:-32000;max:31999" json:"terrain-start-y" xml:"terrain-start-y,attr"`
	CountX                int16 `bns:"count-x;required:true;min:-32000;max:31999" json:"count-x" xml:"count-x,attr"`
	CountY                int16 `bns:"count-y;required:true;min:-32000;max:31999" json:"count-y" xml:"count-y,attr"`
	TerrainOriginX        int32 `bns:"terrain-origin-x;required:true;min:-2147483647" json:"terrain-origin-x" xml:"terrain-origin-x,attr"`
	TerrainOriginY        int32 `bns:"terrain-origin-y;required:true;min:-2147483647" json:"terrain-origin-y" xml:"terrain-origin-y,attr"`
	Description           string `bns:"description;max:50" json:"description" xml:"description,attr"`
	SkipCooking           bool `bns:"skip-cooking;max:0;default:n" json:"skip-cooking" xml:"skip-cooking,attr"`
	ReleaseContentsGroup  int16 `bns:"release-contents-group;max:32767;default:0" json:"release-contents-group" xml:"release-contents-group,attr"`
}

// 指定表名
func (Terrain) TableName() string {
	return "TerrainData.xml"
}

// 指定版本
func (Terrain) TableVersion() string {
	return "0.11"
}

