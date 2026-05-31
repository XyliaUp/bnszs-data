package game

import (
	"bnszs-data/models"
)

// Autotargetparameter 模型
type Autotargetparameter struct {
	models.Record
	StanceType         models.StanceSeq `bns:"stance-type;key:true;required:true;max:0" json:"stance-type" xml:"stance-type,attr"`
	SensitivityLevel   AutotargetparameterSensitivityLevel `bns:"sensitivity-level;key:true;required:true;max:0" json:"sensitivity-level" xml:"sensitivity-level,attr"`
	TargetAngle        []float32 `bns:"target-angle;repeat:4;max:0;default:16" json:"target-angle" xml:"target-angle,attr"`
	TargetBeamWidth    []float32 `bns:"target-beam-width;repeat:4;max:0;default:1.4" json:"target-beam-width" xml:"target-beam-width,attr"`
	TargetBandFirst    []float32 `bns:"target-band-first;repeat:4;max:0;default:5.0" json:"target-band-first" xml:"target-band-first,attr"`
	TargetBandSecond   []float32 `bns:"target-band-second;repeat:4;max:0;default:15.0" json:"target-band-second" xml:"target-band-second,attr"`
	BandCheckLimit     []int16 `bns:"band-check-limit;repeat:4;min:1;max:3;default:3" json:"band-check-limit" xml:"band-check-limit,attr"`
	TargetChangeDelay  []float32 `bns:"target-change-delay;repeat:4;max:0;default:1.0" json:"target-change-delay" xml:"target-change-delay,attr"`
	ThresholdMin       []float32 `bns:"threshold-min;repeat:4;max:0;default:0.0" json:"threshold-min" xml:"threshold-min,attr"`
	ThresholdMax       []float32 `bns:"threshold-max;repeat:4;max:0;default:0.0" json:"threshold-max" xml:"threshold-max,attr"`
	EmptyDelay         []float32 `bns:"empty-delay;repeat:4;max:0;default:1.0" json:"empty-delay" xml:"empty-delay,attr"`
	TargetGatherAngle  float32 `bns:"target-gather-angle;max:0;default:30" json:"target-gather-angle" xml:"target-gather-angle,attr"`
	StunDelay          float32 `bns:"stun-delay;max:0;default:1.0" json:"stun-delay" xml:"stun-delay,attr"`
	KneelDelay         float32 `bns:"kneel-delay;max:0;default:1.0" json:"kneel-delay" xml:"kneel-delay,attr"`
	DownDelay          float32 `bns:"down-delay;max:0;default:1.0" json:"down-delay" xml:"down-delay,attr"`
	MidAirDelay        float32 `bns:"mid-air-delay;max:0;default:1.0" json:"mid-air-delay" xml:"mid-air-delay,attr"`
	SwoonDelay         float32 `bns:"swoon-delay;max:0;default:1.0" json:"swoon-delay" xml:"swoon-delay,attr"`
}

// 指定表名
func (Autotargetparameter) TableName() string {
	return "AutotargetparameterData.xml"
}

// 指定版本
func (Autotargetparameter) TableVersion() string {
	return "0.1"
}


// AutotargetparameterSensitivityLevel 枚举类型定义
type AutotargetparameterSensitivityLevel string

const (
	AutotargetparameterSensitivityLevel_LOW AutotargetparameterSensitivityLevel = "low"
	AutotargetparameterSensitivityLevel_MEDIUM AutotargetparameterSensitivityLevel = "medium"
	AutotargetparameterSensitivityLevel_HIGH AutotargetparameterSensitivityLevel = "high"
)

func (t *AutotargetparameterSensitivityLevel) UnmarshalText(text []byte) error {
	*t = AutotargetparameterSensitivityLevel(string(text))
	return nil
}

