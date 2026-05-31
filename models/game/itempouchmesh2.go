package game

import (
	"bnszs-data/models"
)

// Itempouchmesh2 模型
type Itempouchmesh2 struct {
	models.Record
	PouchAppearance      Itempouchmesh2PouchAppearance `bns:"pouch-appearance;key:true;required:true;max:0" json:"pouch-appearance" xml:"pouch-appearance,attr"`
	NpcGrade2            Itempouchmesh2NpcGrade2 `bns:"npc-grade2;key:true;required:true;max:0" json:"npc-grade2" xml:"npc-grade2,attr"`
	PrivatePouch         bool `bns:"private-pouch;key:true;required:true;max:0" json:"private-pouch" xml:"private-pouch,attr"`
	SkeletalMesh         string `bns:"skeletal-mesh;max:256;default:00009256.item_0009" json:"skeletal-mesh" xml:"skeletal-mesh,attr"`
	AnimSet              string `bns:"anim-set;max:256;default:00006916.DropItem_Anim" json:"anim-set" xml:"anim-set,attr"`
	PhysicsAsset         string `bns:"physics-asset;max:256;default:00009256.item_0009_Physics" json:"physics-asset" xml:"physics-asset,attr"`
	CustomAnim           string `bns:"custom-anim;max:256;default:DropItem_Anim" json:"custom-anim" xml:"custom-anim,attr"`
	DespawnShowdata      string `bns:"despawn-showdata;max:256" json:"despawn-showdata" xml:"despawn-showdata,attr"`
	Icon                 models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
	OwnerParticle        string `bns:"owner-particle;max:256" json:"owner-particle" xml:"owner-particle,attr"`
	MarkParticle         string `bns:"mark-particle;max:256" json:"mark-particle" xml:"mark-particle,attr"`
	DroppedPouchAnimSet  string `bns:"dropped-pouch-anim-set;max:256;default:00006916.DropItem_Anim" json:"dropped-pouch-anim-set" xml:"dropped-pouch-anim-set,attr"`
}

// 指定表名
func (Itempouchmesh2) TableName() string {
	return "Itempouchmesh2Data.xml"
}

// 指定版本
func (Itempouchmesh2) TableVersion() string {
	return "0.5"
}


// Itempouchmesh2PouchAppearance 枚举类型定义
type Itempouchmesh2PouchAppearance string

const (
	Itempouchmesh2PouchAppearance_NONE Itempouchmesh2PouchAppearance = "none"
	Itempouchmesh2PouchAppearance_MONEY Itempouchmesh2PouchAppearance = "money"
	Itempouchmesh2PouchAppearance_EFFECT Itempouchmesh2PouchAppearance = "effect"
	Itempouchmesh2PouchAppearance_DISTRIBUTION_POUCH Itempouchmesh2PouchAppearance = "distribution-pouch"
	Itempouchmesh2PouchAppearance_NORMAL_POUCH_GRADE1 Itempouchmesh2PouchAppearance = "normal-pouch-grade1"
	Itempouchmesh2PouchAppearance_NORMAL_POUCH_GRADE2 Itempouchmesh2PouchAppearance = "normal-pouch-grade2"
	Itempouchmesh2PouchAppearance_NORMAL_POUCH_GRADE3 Itempouchmesh2PouchAppearance = "normal-pouch-grade3"
	Itempouchmesh2PouchAppearance_NORMAL_POUCH_GRADE4 Itempouchmesh2PouchAppearance = "normal-pouch-grade4"
	Itempouchmesh2PouchAppearance_NORMAL_POUCH_GRADE5 Itempouchmesh2PouchAppearance = "normal-pouch-grade5"
	Itempouchmesh2PouchAppearance_NORMAL_POUCH_GRADE6 Itempouchmesh2PouchAppearance = "normal-pouch-grade6"
	Itempouchmesh2PouchAppearance_NORMAL_POUCH_GRADE7 Itempouchmesh2PouchAppearance = "normal-pouch-grade7"
	Itempouchmesh2PouchAppearance_QUALITY_POUCH_GRADE1 Itempouchmesh2PouchAppearance = "quality-pouch-grade1"
	Itempouchmesh2PouchAppearance_QUALITY_POUCH_GRADE2 Itempouchmesh2PouchAppearance = "quality-pouch-grade2"
	Itempouchmesh2PouchAppearance_QUALITY_POUCH_GRADE3 Itempouchmesh2PouchAppearance = "quality-pouch-grade3"
	Itempouchmesh2PouchAppearance_QUALITY_POUCH_GRADE4 Itempouchmesh2PouchAppearance = "quality-pouch-grade4"
	Itempouchmesh2PouchAppearance_QUALITY_POUCH_GRADE5 Itempouchmesh2PouchAppearance = "quality-pouch-grade5"
	Itempouchmesh2PouchAppearance_QUALITY_POUCH_GRADE6 Itempouchmesh2PouchAppearance = "quality-pouch-grade6"
	Itempouchmesh2PouchAppearance_QUALITY_POUCH_GRADE7 Itempouchmesh2PouchAppearance = "quality-pouch-grade7"
	Itempouchmesh2PouchAppearance_HIGH_QUALITY_POUCH_GRADE1 Itempouchmesh2PouchAppearance = "high-quality-pouch-grade1"
	Itempouchmesh2PouchAppearance_HIGH_QUALITY_POUCH_GRADE2 Itempouchmesh2PouchAppearance = "high-quality-pouch-grade2"
	Itempouchmesh2PouchAppearance_HIGH_QUALITY_POUCH_GRADE3 Itempouchmesh2PouchAppearance = "high-quality-pouch-grade3"
	Itempouchmesh2PouchAppearance_HIGH_QUALITY_POUCH_GRADE4 Itempouchmesh2PouchAppearance = "high-quality-pouch-grade4"
	Itempouchmesh2PouchAppearance_HIGH_QUALITY_POUCH_GRADE5 Itempouchmesh2PouchAppearance = "high-quality-pouch-grade5"
	Itempouchmesh2PouchAppearance_HIGH_QUALITY_POUCH_GRADE6 Itempouchmesh2PouchAppearance = "high-quality-pouch-grade6"
	Itempouchmesh2PouchAppearance_HIGH_QUALITY_POUCH_GRADE7 Itempouchmesh2PouchAppearance = "high-quality-pouch-grade7"
	Itempouchmesh2PouchAppearance_NORMAL_BOX_GRADE1 Itempouchmesh2PouchAppearance = "normal-box-grade1"
	Itempouchmesh2PouchAppearance_NORMAL_BOX_GRADE2 Itempouchmesh2PouchAppearance = "normal-box-grade2"
	Itempouchmesh2PouchAppearance_NORMAL_BOX_GRADE3 Itempouchmesh2PouchAppearance = "normal-box-grade3"
	Itempouchmesh2PouchAppearance_NORMAL_BOX_GRADE4 Itempouchmesh2PouchAppearance = "normal-box-grade4"
	Itempouchmesh2PouchAppearance_NORMAL_BOX_GRADE5 Itempouchmesh2PouchAppearance = "normal-box-grade5"
	Itempouchmesh2PouchAppearance_NORMAL_BOX_GRADE6 Itempouchmesh2PouchAppearance = "normal-box-grade6"
	Itempouchmesh2PouchAppearance_NORMAL_BOX_GRADE7 Itempouchmesh2PouchAppearance = "normal-box-grade7"
	Itempouchmesh2PouchAppearance_QUALITY_BOX_GRADE1 Itempouchmesh2PouchAppearance = "quality-box-grade1"
	Itempouchmesh2PouchAppearance_QUALITY_BOX_GRADE2 Itempouchmesh2PouchAppearance = "quality-box-grade2"
	Itempouchmesh2PouchAppearance_QUALITY_BOX_GRADE3 Itempouchmesh2PouchAppearance = "quality-box-grade3"
	Itempouchmesh2PouchAppearance_QUALITY_BOX_GRADE4 Itempouchmesh2PouchAppearance = "quality-box-grade4"
	Itempouchmesh2PouchAppearance_QUALITY_BOX_GRADE5 Itempouchmesh2PouchAppearance = "quality-box-grade5"
	Itempouchmesh2PouchAppearance_QUALITY_BOX_GRADE6 Itempouchmesh2PouchAppearance = "quality-box-grade6"
	Itempouchmesh2PouchAppearance_QUALITY_BOX_GRADE7 Itempouchmesh2PouchAppearance = "quality-box-grade7"
	Itempouchmesh2PouchAppearance_HIGH_QUALITY_BOX_GRADE1 Itempouchmesh2PouchAppearance = "high-quality-box-grade1"
	Itempouchmesh2PouchAppearance_HIGH_QUALITY_BOX_GRADE2 Itempouchmesh2PouchAppearance = "high-quality-box-grade2"
	Itempouchmesh2PouchAppearance_HIGH_QUALITY_BOX_GRADE3 Itempouchmesh2PouchAppearance = "high-quality-box-grade3"
	Itempouchmesh2PouchAppearance_HIGH_QUALITY_BOX_GRADE4 Itempouchmesh2PouchAppearance = "high-quality-box-grade4"
	Itempouchmesh2PouchAppearance_HIGH_QUALITY_BOX_GRADE5 Itempouchmesh2PouchAppearance = "high-quality-box-grade5"
	Itempouchmesh2PouchAppearance_HIGH_QUALITY_BOX_GRADE6 Itempouchmesh2PouchAppearance = "high-quality-box-grade6"
	Itempouchmesh2PouchAppearance_HIGH_QUALITY_BOX_GRADE7 Itempouchmesh2PouchAppearance = "high-quality-box-grade7"
	Itempouchmesh2PouchAppearance_NORMAL_GEMBOX_GRADE1 Itempouchmesh2PouchAppearance = "normal-gembox-grade1"
	Itempouchmesh2PouchAppearance_NORMAL_GEMBOX_GRADE2 Itempouchmesh2PouchAppearance = "normal-gembox-grade2"
	Itempouchmesh2PouchAppearance_NORMAL_GEMBOX_GRADE3 Itempouchmesh2PouchAppearance = "normal-gembox-grade3"
	Itempouchmesh2PouchAppearance_NORMAL_GEMBOX_GRADE4 Itempouchmesh2PouchAppearance = "normal-gembox-grade4"
	Itempouchmesh2PouchAppearance_NORMAL_GEMBOX_GRADE5 Itempouchmesh2PouchAppearance = "normal-gembox-grade5"
	Itempouchmesh2PouchAppearance_NORMAL_GEMBOX_GRADE6 Itempouchmesh2PouchAppearance = "normal-gembox-grade6"
	Itempouchmesh2PouchAppearance_NORMAL_GEMBOX_GRADE7 Itempouchmesh2PouchAppearance = "normal-gembox-grade7"
	Itempouchmesh2PouchAppearance_QUALITY_GEMBOX_GRADE1 Itempouchmesh2PouchAppearance = "quality-gembox-grade1"
	Itempouchmesh2PouchAppearance_QUALITY_GEMBOX_GRADE2 Itempouchmesh2PouchAppearance = "quality-gembox-grade2"
	Itempouchmesh2PouchAppearance_QUALITY_GEMBOX_GRADE3 Itempouchmesh2PouchAppearance = "quality-gembox-grade3"
	Itempouchmesh2PouchAppearance_QUALITY_GEMBOX_GRADE4 Itempouchmesh2PouchAppearance = "quality-gembox-grade4"
	Itempouchmesh2PouchAppearance_QUALITY_GEMBOX_GRADE5 Itempouchmesh2PouchAppearance = "quality-gembox-grade5"
	Itempouchmesh2PouchAppearance_QUALITY_GEMBOX_GRADE6 Itempouchmesh2PouchAppearance = "quality-gembox-grade6"
	Itempouchmesh2PouchAppearance_QUALITY_GEMBOX_GRADE7 Itempouchmesh2PouchAppearance = "quality-gembox-grade7"
	Itempouchmesh2PouchAppearance_HIGH_QUALITY_GEMBOX_GRADE1 Itempouchmesh2PouchAppearance = "high-quality-gembox-grade1"
	Itempouchmesh2PouchAppearance_HIGH_QUALITY_GEMBOX_GRADE2 Itempouchmesh2PouchAppearance = "high-quality-gembox-grade2"
	Itempouchmesh2PouchAppearance_HIGH_QUALITY_GEMBOX_GRADE3 Itempouchmesh2PouchAppearance = "high-quality-gembox-grade3"
	Itempouchmesh2PouchAppearance_HIGH_QUALITY_GEMBOX_GRADE4 Itempouchmesh2PouchAppearance = "high-quality-gembox-grade4"
	Itempouchmesh2PouchAppearance_HIGH_QUALITY_GEMBOX_GRADE5 Itempouchmesh2PouchAppearance = "high-quality-gembox-grade5"
	Itempouchmesh2PouchAppearance_HIGH_QUALITY_GEMBOX_GRADE6 Itempouchmesh2PouchAppearance = "high-quality-gembox-grade6"
	Itempouchmesh2PouchAppearance_HIGH_QUALITY_GEMBOX_GRADE7 Itempouchmesh2PouchAppearance = "high-quality-gembox-grade7"
)

func (t *Itempouchmesh2PouchAppearance) UnmarshalText(text []byte) error {
	*t = Itempouchmesh2PouchAppearance(string(text))
	return nil
}


// Itempouchmesh2NpcGrade2 枚举类型定义
type Itempouchmesh2NpcGrade2 string

const (
	Itempouchmesh2NpcGrade2_NONE Itempouchmesh2NpcGrade2 = "none"
	Itempouchmesh2NpcGrade2_BOSS Itempouchmesh2NpcGrade2 = "boss"
	Itempouchmesh2NpcGrade2_CHAMPION Itempouchmesh2NpcGrade2 = "champion"
	Itempouchmesh2NpcGrade2_NORMAL Itempouchmesh2NpcGrade2 = "normal"
	Itempouchmesh2NpcGrade2_FOLLOWER Itempouchmesh2NpcGrade2 = "follower"
	Itempouchmesh2NpcGrade2_TOOL Itempouchmesh2NpcGrade2 = "tool"
	Itempouchmesh2NpcGrade2_WEAKEST Itempouchmesh2NpcGrade2 = "weakest"
	Itempouchmesh2NpcGrade2_WEAK Itempouchmesh2NpcGrade2 = "weak"
	Itempouchmesh2NpcGrade2_REGULAR Itempouchmesh2NpcGrade2 = "regular"
	Itempouchmesh2NpcGrade2_STRONG Itempouchmesh2NpcGrade2 = "strong"
)

func (t *Itempouchmesh2NpcGrade2) UnmarshalText(text []byte) error {
	*t = Itempouchmesh2NpcGrade2(string(text))
	return nil
}

