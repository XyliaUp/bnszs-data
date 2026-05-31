package game

import (
	"bnszs-data/models"
)

// WorldAccountCard 模型
type WorldAccountCard struct {
	models.Record
	Id                     int16 `bns:"id;key:true;required:true;min:1;max:30000" json:"id" xml:"id,attr"`
	Alias                  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Item                   string `bns:"item;required:true;max:0" json:"item" xml:"item,attr"`
	Disabled               bool `bns:"disabled;max:0;default:n" json:"disabled" xml:"disabled,attr"`
	SortNo                 int16 `bns:"sort-no;min:-32768;max:32767;default:0" json:"sort-no" xml:"sort-no,attr"`
	CardImage              string `bns:"card-image;max:128" json:"card-image" xml:"card-image,attr"`
	CardOriginalImage      []string `bns:"card-original-image;repeat:4;max:128" json:"card-original-image" xml:"card-original-image,attr"`
	CardOriginalImageDesc  []string `bns:"card-original-image-desc;repeat:4;max:0" json:"card-original-image-desc" xml:"card-original-image-desc,attr"`
	SetCardOriginalImage   bool `bns:"set-card-original-image;max:0;default:n" json:"set-card-original-image" xml:"set-card-original-image,attr"`
	SpecialEffect          bool `bns:"special-effect;max:0;default:n" json:"special-effect" xml:"special-effect,attr"`
	Season                 int16 `bns:"season;min:-32768;max:32767;default:0" json:"season" xml:"season,attr"`
	Expedition             []string `bns:"expedition;repeat:8;max:0" json:"expedition" xml:"expedition,attr"`
}

// 指定表名
func (WorldAccountCard) TableName() string {
	return "WorldAccountCardData.xml"
}

// 指定版本
func (WorldAccountCard) TableVersion() string {
	return "0.5"
}

