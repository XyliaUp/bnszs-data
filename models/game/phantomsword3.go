package game

import (
	"bnszs-data/models"
)

// Phantomsword3 模型
type Phantomsword3 struct {
	models.Record
	Id                        int32 `bns:"id;key:true;required:true;min:1;max:200000000" json:"id" xml:"id,attr"`
	VariationId               int8 `bns:"variation-id;key:true;required:true;min:-128;max:127" json:"variation-id" xml:"variation-id,attr"`
	FlyType                   Phantomsword3FlyType `bns:"fly-type;max:0;default:bone" json:"fly-type" xml:"fly-type,attr"`
	ForceCasterFlyAttachTime  int32 `bns:"force-caster-fly-attach-time;max:1000000;default:0" json:"force-caster-fly-attach-time" xml:"force-caster-fly-attach-time,attr"`
	StartBone                 string `bns:"start-bone;max:60" json:"start-bone" xml:"start-bone,attr"`
	AttackBone                string `bns:"attack-bone;max:60" json:"attack-bone" xml:"attack-bone,attr"`
	FireArrivalX              []int8 `bns:"fire-arrival-x;repeat:6;min:-128;max:127;default:0" json:"fire-arrival-x" xml:"fire-arrival-x,attr"`
	FireArrivalY              []int8 `bns:"fire-arrival-y;repeat:6;min:-128;max:127;default:0" json:"fire-arrival-y" xml:"fire-arrival-y,attr"`
	FireAngle                 []int32 `bns:"fire-angle;repeat:6;min:-2147483647;default:-1" json:"fire-angle" xml:"fire-angle,attr"`
	CastShow                  []string `bns:"cast-show;repeat:6;max:256" json:"cast-show" xml:"cast-show,attr"`
	FireShow1                 []string `bns:"fire-show-1;repeat:6;max:256" json:"fire-show-1" xml:"fire-show-1,attr"`
	ExecShow1                 []string `bns:"exec-show-1;repeat:6;max:256" json:"exec-show-1" xml:"exec-show-1,attr"`
	ReturnShow1               []string `bns:"return-show-1;repeat:6;max:256" json:"return-show-1" xml:"return-show-1,attr"`
	ReturnAni1                []string `bns:"return-ani-1;repeat:6;max:60" json:"return-ani-1" xml:"return-ani-1,attr"`
	FireShow2                 []string `bns:"fire-show-2;repeat:6;max:256" json:"fire-show-2" xml:"fire-show-2,attr"`
	ExecShow2                 []string `bns:"exec-show-2;repeat:6;max:256" json:"exec-show-2" xml:"exec-show-2,attr"`
	ReturnShow2               []string `bns:"return-show-2;repeat:6;max:256" json:"return-show-2" xml:"return-show-2,attr"`
	ReturnAni2                []string `bns:"return-ani-2;repeat:6;max:60" json:"return-ani-2" xml:"return-ani-2,attr"`
	FireShow3                 []string `bns:"fire-show-3;repeat:6;max:256" json:"fire-show-3" xml:"fire-show-3,attr"`
	ExecShow3                 []string `bns:"exec-show-3;repeat:6;max:256" json:"exec-show-3" xml:"exec-show-3,attr"`
	ReturnShow3               []string `bns:"return-show-3;repeat:6;max:256" json:"return-show-3" xml:"return-show-3,attr"`
	ReturnAni3                []string `bns:"return-ani-3;repeat:6;max:60" json:"return-ani-3" xml:"return-ani-3,attr"`
	FireShow4                 []string `bns:"fire-show-4;repeat:6;max:256" json:"fire-show-4" xml:"fire-show-4,attr"`
	ExecShow4                 []string `bns:"exec-show-4;repeat:6;max:256" json:"exec-show-4" xml:"exec-show-4,attr"`
	ReturnShow4               []string `bns:"return-show-4;repeat:6;max:256" json:"return-show-4" xml:"return-show-4,attr"`
	ReturnAni4                []string `bns:"return-ani-4;repeat:6;max:60" json:"return-ani-4" xml:"return-ani-4,attr"`
	FireShow5                 []string `bns:"fire-show-5;repeat:6;max:256" json:"fire-show-5" xml:"fire-show-5,attr"`
	ExecShow5                 []string `bns:"exec-show-5;repeat:6;max:256" json:"exec-show-5" xml:"exec-show-5,attr"`
	ReturnShow5               []string `bns:"return-show-5;repeat:6;max:256" json:"return-show-5" xml:"return-show-5,attr"`
	ReturnAni5                []string `bns:"return-ani-5;repeat:6;max:60" json:"return-ani-5" xml:"return-ani-5,attr"`
	DespawnShow               []string `bns:"despawn-show;repeat:6;max:256" json:"despawn-show" xml:"despawn-show,attr"`
	DelayRespawnTime          int32 `bns:"delay-respawn-time;max:1000000;default:0" json:"delay-respawn-time" xml:"delay-respawn-time,attr"`
	DelayRespawnShow          string `bns:"delay-respawn-show;max:256" json:"delay-respawn-show" xml:"delay-respawn-show,attr"`
}

// 指定表名
func (Phantomsword3) TableName() string {
	return "Phantomsword3Data.xml"
}

// 指定版本
func (Phantomsword3) TableVersion() string {
	return "1.19"
}


// Phantomsword3FlyType 枚举类型定义
type Phantomsword3FlyType string

const (
	Phantomsword3FlyType_NONE Phantomsword3FlyType = "none"
	Phantomsword3FlyType_BONE Phantomsword3FlyType = "bone"
	Phantomsword3FlyType_BONE_POS_ONLY Phantomsword3FlyType = "bone-pos-only"
	Phantomsword3FlyType_FORCE_CASTER_BONE Phantomsword3FlyType = "force-caster-bone"
	Phantomsword3FlyType_FORCE_CASTER_BONE_POS_ONLY Phantomsword3FlyType = "force-caster-bone-pos-only"
	Phantomsword3FlyType_GROUND Phantomsword3FlyType = "ground"
	Phantomsword3FlyType_LASER Phantomsword3FlyType = "laser"
	Phantomsword3FlyType_NINECURVE Phantomsword3FlyType = "ninecurve"
)

func (t *Phantomsword3FlyType) UnmarshalText(text []byte) error {
	*t = Phantomsword3FlyType(string(text))
	return nil
}

