package game

import (
	"bnszs-data/models"
)

// Gathersource 模型
type Gathersource struct {
	models.Record
	Id                    int64 `bns:"id;key:true;required:true;min:-9223372036854775807;max:9223372036854775807" json:"id" xml:"id,attr"`
	Alias                 string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	GatherType            GathersourceGatherType `bns:"gather-type;required:true;max:0" json:"gather-type" xml:"gather-type,attr"`
	RequiredPcLevel       int16 `bns:"required-pc-level;min:1;max:100;default:1" json:"required-pc-level" xml:"required-pc-level,attr"`
	RequiredGatherLevel   int8 `bns:"required-gather-level;min:-128;max:127;default:1" json:"required-gather-level" xml:"required-gather-level,attr"`
	MaxRange              models.Distance `bns:"max-range;min:-32768;max:32767;default:0" json:"max-range" xml:"max-range,attr"`
	Item                  []string `bns:"item;repeat:4;max:0" json:"item" xml:"item,attr"`
	ItemCountMin          []int8 `bns:"item-count-min;repeat:4;min:1;max:100;default:1" json:"item-count-min" xml:"item-count-min,attr"`
	ItemCountMax          []int8 `bns:"item-count-max;repeat:4;min:1;max:100;default:1" json:"item-count-max" xml:"item-count-max,attr"`
	ItemProbability       []int8 `bns:"item-probability;repeat:4;max:100;default:0" json:"item-probability" xml:"item-probability,attr"`
	RewardExp             int16 `bns:"reward-exp;min:-32768;max:32767;default:0" json:"reward-exp" xml:"reward-exp,attr"`
	GatherActionDuration  string `bns:"gather-action-duration;min:-2147483647;default:0" json:"gather-action-duration" xml:"gather-action-duration,attr"`
	RespawnTime           string `bns:"respawn-time;min:-2147483647;default:0" json:"respawn-time" xml:"respawn-time,attr"`
	MeshName              string `bns:"mesh-name;required:true;max:50" json:"mesh-name" xml:"mesh-name,attr"`
	AnimsetName           string `bns:"animset-name;required:true;max:50" json:"animset-name" xml:"animset-name,attr"`
	GatherStartAnimname   string `bns:"gather-start-animname;required:true;max:50" json:"gather-start-animname" xml:"gather-start-animname,attr"`
	GatherEndAnimname     string `bns:"gather-end-animname;required:true;max:50" json:"gather-end-animname" xml:"gather-end-animname,attr"`
	GatherStayAnimname    string `bns:"gather-stay-animname;required:true;max:50" json:"gather-stay-animname" xml:"gather-stay-animname,attr"`
}

// 指定表名
func (Gathersource) TableName() string {
	return "GathersourceData.xml"
}

// 指定版本
func (Gathersource) TableVersion() string {
	return "1.0"
}


// GathersourceGatherType 枚举类型定义
type GathersourceGatherType string

const (
	GathersourceGatherType_HAND_COLLECTION GathersourceGatherType = "hand-collection"
)

func (t *GathersourceGatherType) UnmarshalText(text []byte) error {
	*t = GathersourceGatherType(string(text))
	return nil
}

