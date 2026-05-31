package game

import (
	"bnszs-data/models"
)

// Mapoverlay 模型
type Mapoverlay struct {
	models.Record
	Id            int32 `bns:"id;key:true;required:true;min:-2147483647" json:"id" xml:"id,attr"`
	Alias         string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Mapid         int32 `bns:"mapid;required:true;min:-2147483647" json:"mapid" xml:"mapid,attr"`
	PositionX     int16 `bns:"position-x;min:-32768;max:32767;default:0" json:"position-x" xml:"position-x,attr"`
	PositionY     int16 `bns:"position-y;min:-32768;max:32767;default:0" json:"position-y" xml:"position-y,attr"`
	SizeX         int16 `bns:"size-x;min:-32768;max:32767;default:0" json:"size-x" xml:"size-x,attr"`
	SizeY         int16 `bns:"size-y;min:-32768;max:32767;default:0" json:"size-y" xml:"size-y,attr"`
	Opacity       int16 `bns:"opacity;min:-32768;max:32767;default:0" json:"opacity" xml:"opacity,attr"`
	Imageset      string `bns:"imageset;max:128" json:"imageset" xml:"imageset,attr"`
	MaskImageset  string `bns:"mask-imageset;max:128" json:"mask-imageset" xml:"mask-imageset,attr"`
	Area          string `bns:"area;max:0" json:"area" xml:"area,attr"`
}

// 指定表名
func (Mapoverlay) TableName() string {
	return "MapoverlayData.xml"
}

// 指定版本
func (Mapoverlay) TableVersion() string {
	return "0.8"
}

