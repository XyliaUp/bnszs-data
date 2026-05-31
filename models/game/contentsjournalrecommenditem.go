package game

import (
	"bnszs-data/models"
)

// Contentsjournalrecommenditem 模型
type Contentsjournalrecommenditem struct {
	models.Record
	Alias                      string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	WeaponRecommendScore       int32 `bns:"weapon-recommend-score;min:-2147483647;default:0" json:"weapon-recommend-score" xml:"weapon-recommend-score,attr"`
	NecklaceRecommendScore     int32 `bns:"necklace-recommend-score;min:-2147483647;default:0" json:"necklace-recommend-score" xml:"necklace-recommend-score,attr"`
	EarringRecommendScore      int32 `bns:"earring-recommend-score;min:-2147483647;default:0" json:"earring-recommend-score" xml:"earring-recommend-score,attr"`
	RingRecommendScore         int32 `bns:"ring-recommend-score;min:-2147483647;default:0" json:"ring-recommend-score" xml:"ring-recommend-score,attr"`
	BraceletRecommendScore     int32 `bns:"bracelet-recommend-score;min:-2147483647;default:0" json:"bracelet-recommend-score" xml:"bracelet-recommend-score,attr"`
	BeltRecommendScore         int32 `bns:"belt-recommend-score;min:-2147483647;default:0" json:"belt-recommend-score" xml:"belt-recommend-score,attr"`
	GlovesRecommendScore       int32 `bns:"gloves-recommend-score;min:-2147483647;default:0" json:"gloves-recommend-score" xml:"gloves-recommend-score,attr"`
	Soul1RecommendScore        int32 `bns:"soul-1-recommend-score;min:-2147483647;default:0" json:"soul-1-recommend-score" xml:"soul-1-recommend-score,attr"`
	Soul2RecommendScore        int32 `bns:"soul-2-recommend-score;min:-2147483647;default:0" json:"soul-2-recommend-score" xml:"soul-2-recommend-score,attr"`
	PetRecommendScore          int32 `bns:"pet-recommend-score;min:-2147483647;default:0" json:"pet-recommend-score" xml:"pet-recommend-score,attr"`
	Rune1RecommendScore        int32 `bns:"rune-1-recommend-score;min:-2147483647;default:0" json:"rune-1-recommend-score" xml:"rune-1-recommend-score,attr"`
	Rune2RecommendScore        int32 `bns:"rune-2-recommend-score;min:-2147483647;default:0" json:"rune-2-recommend-score" xml:"rune-2-recommend-score,attr"`
	NovaRecommendScore         int32 `bns:"nova-recommend-score;min:-2147483647;default:0" json:"nova-recommend-score" xml:"nova-recommend-score,attr"`
	SkillStone1RecommendScore  int32 `bns:"skill-stone-1-recommend-score;min:-2147483647;default:0" json:"skill-stone-1-recommend-score" xml:"skill-stone-1-recommend-score,attr"`
	SkillStone2RecommendScore  int32 `bns:"skill-stone-2-recommend-score;min:-2147483647;default:0" json:"skill-stone-2-recommend-score" xml:"skill-stone-2-recommend-score,attr"`
}

// 指定表名
func (Contentsjournalrecommenditem) TableName() string {
	return "ContentsjournalrecommenditemData.xml"
}

// 指定版本
func (Contentsjournalrecommenditem) TableVersion() string {
	return "0.3"
}

