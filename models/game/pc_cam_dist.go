package game

import (
	"bnszs-data/models"
)

// PcCamDist 模型
type PcCamDist struct {
	models.Record
	Race                     models.RaceSeq `bns:"race;key:true;required:true;max:0" json:"race" xml:"race,attr"`
	Sex                      models.SexSeq `bns:"sex;key:true;required:true;max:0" json:"sex" xml:"sex,attr"`
	Stance                   models.StanceSeq `bns:"stance;key:true;required:true;max:0" json:"stance" xml:"stance,attr"`
	CombatMode               bool `bns:"combat-mode;key:true;required:true;max:0" json:"combat-mode" xml:"combat-mode,attr"`
	HeightTransition         float32 `bns:"height-transition;max:0;default:180" json:"height-transition" xml:"height-transition,attr"`
	MiddleTransition         float32 `bns:"middle-transition;max:0;default:180" json:"middle-transition" xml:"middle-transition,attr"`
	FarLimitMin              float32 `bns:"far-limit-min;max:0;default:300" json:"far-limit-min" xml:"far-limit-min,attr"`
	FarLimitMax              float32 `bns:"far-limit-max;max:0;default:700" json:"far-limit-max" xml:"far-limit-max,attr"`
	WorldbossCameraLimitMin  float32 `bns:"worldboss-camera-limit-min;max:0;default:300" json:"worldboss-camera-limit-min" xml:"worldboss-camera-limit-min,attr"`
	WorldbossCameraLimitMax  float32 `bns:"worldboss-camera-limit-max;max:0;default:700" json:"worldboss-camera-limit-max" xml:"worldboss-camera-limit-max,attr"`
	Transparency             float32 `bns:"transparency;max:0;default:45" json:"transparency" xml:"transparency,attr"`
	FarHeight                float32 `bns:"far-height;max:0;default:72" json:"far-height" xml:"far-height,attr"`
	MiddleHeight             float32 `bns:"middle-height;max:0;default:72" json:"middle-height" xml:"middle-height,attr"`
	NearHeight               float32 `bns:"near-height;max:0;default:70" json:"near-height" xml:"near-height,attr"`
	ModulateFactor           float32 `bns:"modulate-factor;max:0;default:70" json:"modulate-factor" xml:"modulate-factor,attr"`
}

// 指定表名
func (PcCamDist) TableName() string {
	return "PcCamDistData.xml"
}

// 指定版本
func (PcCamDist) TableVersion() string {
	return "0.5"
}

