package game

import (
	"bnszs-data/models"
)

// Itemgearscore 模型
type Itemgearscore struct {
	models.Record
	Level         int8 `bns:"level;key:true;required:true;min:-128;max:127" json:"level" xml:"level,attr"`
	MasteryLevel  int8 `bns:"mastery-level;key:true;required:true;min:-128;max:127" json:"mastery-level" xml:"mastery-level,attr"`
	Alias         string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	WeaponMin     int32 `bns:"weapon-min;min:-2147483647;default:0" json:"weapon-min" xml:"weapon-min,attr"`
	WeaponMax     int32 `bns:"weapon-max;min:-2147483647;default:0" json:"weapon-max" xml:"weapon-max,attr"`
	RingMin       int32 `bns:"ring-min;min:-2147483647;default:0" json:"ring-min" xml:"ring-min,attr"`
	RingMax       int32 `bns:"ring-max;min:-2147483647;default:0" json:"ring-max" xml:"ring-max,attr"`
	EarringMin    int32 `bns:"earring-min;min:-2147483647;default:0" json:"earring-min" xml:"earring-min,attr"`
	EarringMax    int32 `bns:"earring-max;min:-2147483647;default:0" json:"earring-max" xml:"earring-max,attr"`
	NecklaceMin   int32 `bns:"necklace-min;min:-2147483647;default:0" json:"necklace-min" xml:"necklace-min,attr"`
	NecklaceMax   int32 `bns:"necklace-max;min:-2147483647;default:0" json:"necklace-max" xml:"necklace-max,attr"`
	BraceletMin   int32 `bns:"bracelet-min;min:-2147483647;default:0" json:"bracelet-min" xml:"bracelet-min,attr"`
	BraceletMax   int32 `bns:"bracelet-max;min:-2147483647;default:0" json:"bracelet-max" xml:"bracelet-max,attr"`
	BeltMin       int32 `bns:"belt-min;min:-2147483647;default:0" json:"belt-min" xml:"belt-min,attr"`
	BeltMax       int32 `bns:"belt-max;min:-2147483647;default:0" json:"belt-max" xml:"belt-max,attr"`
	SoulMin       int32 `bns:"soul-min;min:-2147483647;default:0" json:"soul-min" xml:"soul-min,attr"`
	SoulMax       int32 `bns:"soul-max;min:-2147483647;default:0" json:"soul-max" xml:"soul-max,attr"`
	Soul2Min      int32 `bns:"soul-2-min;min:-2147483647;default:0" json:"soul-2-min" xml:"soul-2-min,attr"`
	Soul2Max      int32 `bns:"soul-2-max;min:-2147483647;default:0" json:"soul-2-max" xml:"soul-2-max,attr"`
	Pet1Min       int32 `bns:"pet-1-min;min:-2147483647;default:0" json:"pet-1-min" xml:"pet-1-min,attr"`
	Pet1Max       int32 `bns:"pet-1-max;min:-2147483647;default:0" json:"pet-1-max" xml:"pet-1-max,attr"`
	Rune1Min      int32 `bns:"rune-1-min;min:-2147483647;default:0" json:"rune-1-min" xml:"rune-1-min,attr"`
	Rune1Max      int32 `bns:"rune-1-max;min:-2147483647;default:0" json:"rune-1-max" xml:"rune-1-max,attr"`
	Rune2Min      int32 `bns:"rune-2-min;min:-2147483647;default:0" json:"rune-2-min" xml:"rune-2-min,attr"`
	Rune2Max      int32 `bns:"rune-2-max;min:-2147483647;default:0" json:"rune-2-max" xml:"rune-2-max,attr"`
	GlovesMin     int32 `bns:"gloves-min;min:-2147483647;default:0" json:"gloves-min" xml:"gloves-min,attr"`
	GlovesMax     int32 `bns:"gloves-max;min:-2147483647;default:0" json:"gloves-max" xml:"gloves-max,attr"`
	NovaMin       int32 `bns:"nova-min;min:-2147483647;default:0" json:"nova-min" xml:"nova-min,attr"`
	NovaMax       int32 `bns:"nova-max;min:-2147483647;default:0" json:"nova-max" xml:"nova-max,attr"`
}

// 指定表名
func (Itemgearscore) TableName() string {
	return "ItemgearscoreData.xml"
}

// 指定版本
func (Itemgearscore) TableVersion() string {
	return "0.4"
}

