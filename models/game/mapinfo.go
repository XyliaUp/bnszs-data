package game

import (
	"bnszs-data/models"
)

// Mapinfo 模型
type Mapinfo struct {
	models.Record
	Id                           int16 `bns:"id;key:true;required:true;min:-32768;max:32767" json:"id" xml:"id,attr"`
	Alias                        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	GroupId                      int16 `bns:"group-id;min:-32768;max:32767;default:0" json:"group-id" xml:"group-id,attr"`
	Floor                        int16 `bns:"floor;min:-32768;max:32767;default:0" json:"floor" xml:"floor,attr"`
	Name2                        string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	ParentMapinfo                string `bns:"parent-mapinfo;max:0" json:"parent-mapinfo" xml:"parent-mapinfo,attr"`
	Scale                        float32 `bns:"scale;max:0;default:0" json:"scale" xml:"scale,attr"`
	District                     string `bns:"district;max:0" json:"district" xml:"district,attr"`
	MapGroup1                    string `bns:"map-group-1;max:0" json:"map-group-1" xml:"map-group-1,attr"`
	MapGroup2                    string `bns:"map-group-2;max:0" json:"map-group-2" xml:"map-group-2,attr"`
	LocalAxisX                   float32 `bns:"local-axis-x;max:0;default:0" json:"local-axis-x" xml:"local-axis-x,attr"`
	LocalAxisY                   float32 `bns:"local-axis-y;max:0;default:0" json:"local-axis-y" xml:"local-axis-y,attr"`
	ImageSize                    int16 `bns:"image-size;min:-32768;max:32767;default:1" json:"image-size" xml:"image-size,attr"`
	Imageset                     string `bns:"imageset;max:256" json:"imageset" xml:"imageset,attr"`
	ImagesetAlphamap             string `bns:"imageset-alphamap;max:256" json:"imageset-alphamap" xml:"imageset-alphamap,attr"`
	ImagesetConditionCategory    MapinfoImagesetConditionCategory `bns:"imageset-condition-category;max:0;default:none" json:"imageset-condition-category" xml:"imageset-condition-category,attr"`
	ImagesetConditionValue       int64 `bns:"imageset-condition-value;min:-9223372036854775807;max:9223372036854775807;default:0" json:"imageset-condition-value" xml:"imageset-condition-value,attr"`
	ConditionalImageset          string `bns:"conditional-imageset;max:256" json:"conditional-imageset" xml:"conditional-imageset,attr"`
	ConditionalImagesetAlphamap  string `bns:"conditional-imageset-alphamap;max:256" json:"conditional-imageset-alphamap" xml:"conditional-imageset-alphamap,attr"`
	Overlay                      []string `bns:"overlay;repeat:30;max:0" json:"overlay" xml:"overlay,attr"`
	UsePosInParent               bool `bns:"use-pos-in-parent;max:0;default:n" json:"use-pos-in-parent" xml:"use-pos-in-parent,attr"`
	PosInParentX                 float32 `bns:"pos-in-parent-x;max:0;default:0" json:"pos-in-parent-x" xml:"pos-in-parent-x,attr"`
	PosInParentY                 float32 `bns:"pos-in-parent-y;max:0;default:0" json:"pos-in-parent-y" xml:"pos-in-parent-y,attr"`
	Terrain                      string `bns:"terrain;max:0" json:"terrain" xml:"terrain,attr"`
	Zoom                         float32 `bns:"zoom;max:0;default:1.0" json:"zoom" xml:"zoom,attr"`
	SortNo                       int16 `bns:"sort-no;min:-32768;max:30000;default:0" json:"sort-no" xml:"sort-no,attr"`
	ShowNavigaionList            bool `bns:"show-navigaion-list;max:0;default:true" json:"show-navigaion-list" xml:"show-navigaion-list,attr"`
	ArenaDungeonParentMapinfo    string `bns:"arena-dungeon-parent-mapinfo;max:0" json:"arena-dungeon-parent-mapinfo" xml:"arena-dungeon-parent-mapinfo,attr"`
	ArenaDungeonUsePosInParent   bool `bns:"arena-dungeon-use-pos-in-parent;max:0;default:n" json:"arena-dungeon-use-pos-in-parent" xml:"arena-dungeon-use-pos-in-parent,attr"`
	ArenaDungeonPosInParentX     float32 `bns:"arena-dungeon-pos-in-parent-x;max:0;default:0" json:"arena-dungeon-pos-in-parent-x" xml:"arena-dungeon-pos-in-parent-x,attr"`
	ArenaDungeonPosInParentY     float32 `bns:"arena-dungeon-pos-in-parent-y;max:0;default:0" json:"arena-dungeon-pos-in-parent-y" xml:"arena-dungeon-pos-in-parent-y,attr"`
	Capital                      bool `bns:"capital;max:0;default:n" json:"capital" xml:"capital,attr"`
}

// 指定表名
func (Mapinfo) TableName() string {
	return "MapinfoData.xml"
}

// 指定版本
func (Mapinfo) TableVersion() string {
	return "1.5"
}


// MapinfoImagesetConditionCategory 枚举类型定义
type MapinfoImagesetConditionCategory string

const (
	MapinfoImagesetConditionCategory_NONE MapinfoImagesetConditionCategory = "none"
	MapinfoImagesetConditionCategory_QUEST_COMPLETE MapinfoImagesetConditionCategory = "quest-complete"
)

func (t *MapinfoImagesetConditionCategory) UnmarshalText(text []byte) error {
	*t = MapinfoImagesetConditionCategory(string(text))
	return nil
}

