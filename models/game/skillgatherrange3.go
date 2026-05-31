package game

import (
	"bnszs-data/models"
)

// Skillgatherrange3 模型
type Skillgatherrange3 struct {
	models.Record
	Alias                          string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	CastDirCaster                  Skillgatherrange3CastDirCaster `bns:"cast-dir-caster;max:0;default:360" json:"cast-dir-caster" xml:"cast-dir-caster,attr"`
	CastDirTarget                  Skillgatherrange3CastDirTarget `bns:"cast-dir-target;max:0;default:360" json:"cast-dir-target" xml:"cast-dir-target,attr"`
	RangeCastMin                   models.Distance `bns:"range-cast-min;max:5000;default:0" json:"range-cast-min" xml:"range-cast-min,attr"`
	RangeCastMax                   models.Distance `bns:"range-cast-max;max:5000;default:5000" json:"range-cast-max" xml:"range-cast-max,attr"`
	RangeCastHeight                models.Distance `bns:"range-cast-height;max:5000;default:5000" json:"range-cast-height" xml:"range-cast-height,attr"`
	RangeCastDepth                 models.Distance `bns:"range-cast-depth;max:5000;default:5000" json:"range-cast-depth" xml:"range-cast-depth,attr"`
	RangeCastLaserWidth            models.Distance `bns:"range-cast-laser-width;max:5000;default:0" json:"range-cast-laser-width" xml:"range-cast-laser-width,attr"`
	GatherRadiusMin                []models.Distance `bns:"gather-radius-min;repeat:5;max:5000;default:0" json:"gather-radius-min" xml:"gather-radius-min,attr"`
	GatherRadiusMax                []models.Distance `bns:"gather-radius-max;repeat:5;max:5000;default:0" json:"gather-radius-max" xml:"gather-radius-max,attr"`
	GatherLaserWidthMin            []models.Distance `bns:"gather-laser-width-min;repeat:5;max:5000;default:0" json:"gather-laser-width-min" xml:"gather-laser-width-min,attr"`
	GatherLaserWidthMax            []models.Distance `bns:"gather-laser-width-max;repeat:5;max:5000;default:0" json:"gather-laser-width-max" xml:"gather-laser-width-max,attr"`
	GatherLaserFrontDistanceMin    []models.Distance `bns:"gather-laser-front-distance-min;repeat:5;max:5000;default:0" json:"gather-laser-front-distance-min" xml:"gather-laser-front-distance-min,attr"`
	GatherLaserFrontDistanceMax    []models.Distance `bns:"gather-laser-front-distance-max;repeat:5;max:5000;default:0" json:"gather-laser-front-distance-max" xml:"gather-laser-front-distance-max,attr"`
	GatherLaserBackDistanceMin     []models.Distance `bns:"gather-laser-back-distance-min;repeat:5;max:5000;default:0" json:"gather-laser-back-distance-min" xml:"gather-laser-back-distance-min,attr"`
	GatherLaserBackDistanceMax     []models.Distance `bns:"gather-laser-back-distance-max;repeat:5;max:5000;default:0" json:"gather-laser-back-distance-max" xml:"gather-laser-back-distance-max,attr"`
	ShiftingLaserWidthMin          models.Distance `bns:"shifting-laser-width-min;max:5000;default:0" json:"shifting-laser-width-min" xml:"shifting-laser-width-min,attr"`
	ShiftingLaserWidthMax          models.Distance `bns:"shifting-laser-width-max;max:5000;default:0" json:"shifting-laser-width-max" xml:"shifting-laser-width-max,attr"`
	ShiftingLaserDistanceMin       models.Distance `bns:"shifting-laser-distance-min;max:5000;default:0" json:"shifting-laser-distance-min" xml:"shifting-laser-distance-min,attr"`
	ShiftingLaserDistanceMax       models.Distance `bns:"shifting-laser-distance-max;max:5000;default:0" json:"shifting-laser-distance-max" xml:"shifting-laser-distance-max,attr"`
	ShiftingLaserHeight            models.Distance `bns:"shifting-laser-height;max:5000;default:0" json:"shifting-laser-height" xml:"shifting-laser-height,attr"`
	ShiftingLaserDepth             models.Distance `bns:"shifting-laser-depth;max:5000;default:0" json:"shifting-laser-depth" xml:"shifting-laser-depth,attr"`
	ShiftingLaserOffset            models.Distance `bns:"shifting-laser-offset;max:5000;default:0" json:"shifting-laser-offset" xml:"shifting-laser-offset,attr"`
	TargetZ                        []models.Distance `bns:"target-z;repeat:5;max:5000;default:0" json:"target-z" xml:"target-z,attr"`
	SummonBasePosType              Skillgatherrange3SummonBasePosType `bns:"summon-base-pos-type;max:0;default:caster" json:"summon-base-pos-type" xml:"summon-base-pos-type,attr"`
	SummonBasePosRelativeDistance  models.Distance `bns:"summon-base-pos-relative-distance;min:44;max:250;default:44" json:"summon-base-pos-relative-distance" xml:"summon-base-pos-relative-distance,attr"`
	SummonBaseDirType              Skillgatherrange3SummonBaseDirType `bns:"summon-base-dir-type;max:0;default:caster" json:"summon-base-dir-type" xml:"summon-base-dir-type,attr"`
	SummonBaseDirRelativeAngle     int16 `bns:"summon-base-dir-relative-angle;min:-360;max:360;default:0" json:"summon-base-dir-relative-angle" xml:"summon-base-dir-relative-angle,attr"`
}

// 指定表名
func (Skillgatherrange3) TableName() string {
	return "Skillgatherrange3Data.xml"
}

// 指定版本
func (Skillgatherrange3) TableVersion() string {
	return "0.17"
}


// Skillgatherrange3CastDirCaster 枚举类型定义
type Skillgatherrange3CastDirCaster string

const (
	Skillgatherrange3CastDirCaster_360 Skillgatherrange3CastDirCaster = "360"
	Skillgatherrange3CastDirCaster_FRONT_180 Skillgatherrange3CastDirCaster = "front-180"
	Skillgatherrange3CastDirCaster_BACK_180 Skillgatherrange3CastDirCaster = "back-180"
	Skillgatherrange3CastDirCaster_FRONT_90 Skillgatherrange3CastDirCaster = "front-90"
	Skillgatherrange3CastDirCaster_BACK_90 Skillgatherrange3CastDirCaster = "back-90"
	Skillgatherrange3CastDirCaster_FRONT_15 Skillgatherrange3CastDirCaster = "front-15"
	Skillgatherrange3CastDirCaster_FRONT_30 Skillgatherrange3CastDirCaster = "front-30"
	Skillgatherrange3CastDirCaster_FRONT_45 Skillgatherrange3CastDirCaster = "front-45"
	Skillgatherrange3CastDirCaster_FRONT_60 Skillgatherrange3CastDirCaster = "front-60"
	Skillgatherrange3CastDirCaster_FRONT_120 Skillgatherrange3CastDirCaster = "front-120"
	Skillgatherrange3CastDirCaster_FRONT_270 Skillgatherrange3CastDirCaster = "front-270"
)

func (t *Skillgatherrange3CastDirCaster) UnmarshalText(text []byte) error {
	*t = Skillgatherrange3CastDirCaster(string(text))
	return nil
}


// Skillgatherrange3CastDirTarget 枚举类型定义
type Skillgatherrange3CastDirTarget string

const (
	Skillgatherrange3CastDirTarget_360 Skillgatherrange3CastDirTarget = "360"
	Skillgatherrange3CastDirTarget_FRONT_180 Skillgatherrange3CastDirTarget = "front-180"
	Skillgatherrange3CastDirTarget_BACK_180 Skillgatherrange3CastDirTarget = "back-180"
	Skillgatherrange3CastDirTarget_FRONT_90 Skillgatherrange3CastDirTarget = "front-90"
	Skillgatherrange3CastDirTarget_BACK_90 Skillgatherrange3CastDirTarget = "back-90"
	Skillgatherrange3CastDirTarget_FRONT_15 Skillgatherrange3CastDirTarget = "front-15"
	Skillgatherrange3CastDirTarget_FRONT_30 Skillgatherrange3CastDirTarget = "front-30"
	Skillgatherrange3CastDirTarget_FRONT_45 Skillgatherrange3CastDirTarget = "front-45"
	Skillgatherrange3CastDirTarget_FRONT_60 Skillgatherrange3CastDirTarget = "front-60"
	Skillgatherrange3CastDirTarget_FRONT_120 Skillgatherrange3CastDirTarget = "front-120"
	Skillgatherrange3CastDirTarget_FRONT_270 Skillgatherrange3CastDirTarget = "front-270"
)

func (t *Skillgatherrange3CastDirTarget) UnmarshalText(text []byte) error {
	*t = Skillgatherrange3CastDirTarget(string(text))
	return nil
}


// Skillgatherrange3SummonBasePosType 枚举类型定义
type Skillgatherrange3SummonBasePosType string

const (
	Skillgatherrange3SummonBasePosType_CASTER Skillgatherrange3SummonBasePosType = "caster"
	Skillgatherrange3SummonBasePosType_TARGET Skillgatherrange3SummonBasePosType = "target"
)

func (t *Skillgatherrange3SummonBasePosType) UnmarshalText(text []byte) error {
	*t = Skillgatherrange3SummonBasePosType(string(text))
	return nil
}


// Skillgatherrange3SummonBaseDirType 枚举类型定义
type Skillgatherrange3SummonBaseDirType string

const (
	Skillgatherrange3SummonBaseDirType_CASTER Skillgatherrange3SummonBaseDirType = "caster"
	Skillgatherrange3SummonBaseDirType_TARGET Skillgatherrange3SummonBaseDirType = "target"
	Skillgatherrange3SummonBaseDirType_CASTER_TO_TARGET Skillgatherrange3SummonBaseDirType = "caster-to-target"
)

func (t *Skillgatherrange3SummonBaseDirType) UnmarshalText(text []byte) error {
	*t = Skillgatherrange3SummonBaseDirType(string(text))
	return nil
}

