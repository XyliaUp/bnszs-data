package game

import (
	"bnszs-data/models"
)

// SummonedAppearance 模型
type SummonedAppearance struct {
	models.Record
	Race        models.RaceSeq `bns:"race;key:true;max:0;default:race-none" json:"race" xml:"race,attr"`
	Animset     string `bns:"animset;max:256" json:"animset" xml:"animset,attr"`
	Moveanim    string `bns:"moveanim;max:0" json:"moveanim" xml:"moveanim,attr"`
	Appearance  string `bns:"appearance;max:0" json:"appearance" xml:"appearance,attr"`
	Sword       string `bns:"sword;max:256;default:sword mesh asset" json:"sword" xml:"sword,attr"`
	GloveR      string `bns:"glove-r;max:256;default:right-glove mesh asset" json:"glove-r" xml:"glove-r,attr"`
	GloveL      string `bns:"glove-l;max:256;default:left-glove mesh asset" json:"glove-l" xml:"glove-l,attr"`
	Hammer      string `bns:"hammer;max:256;default:hammer mesh asset" json:"hammer" xml:"hammer,attr"`
	GunR        string `bns:"gun-r;max:256;default:right-gun mesh asset" json:"gun-r" xml:"gun-r,attr"`
	GunL        string `bns:"gun-l;max:256;default:left-gun mesh asset" json:"gun-l" xml:"gun-l,attr"`
}

// 指定表名
func (SummonedAppearance) TableName() string {
	return "SummonedAppearanceData.xml"
}

// 指定版本
func (SummonedAppearance) TableVersion() string {
	return "0.8"
}

