package game

import (
	"bnszs-data/models"
)

// Battleroyalfieldeffectpouchmesh 模型
type Battleroyalfieldeffectpouchmesh struct {
	models.Record
	Alias          string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	SkeletalMesh   string `bns:"skeletal-mesh;max:128;default:00009256.item_0009" json:"skeletal-mesh" xml:"skeletal-mesh,attr"`
	AnimSet        string `bns:"anim-set;max:128;default:00006916.DropItem_Anim" json:"anim-set" xml:"anim-set,attr"`
	PhysicsAsset   string `bns:"physics-asset;max:128;default:00009256.item_0009_Physics" json:"physics-asset" xml:"physics-asset,attr"`
	Icon           models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
	OwnerParticle  string `bns:"owner-particle;max:50" json:"owner-particle" xml:"owner-particle,attr"`
	MarkParticle   string `bns:"mark-particle;max:50" json:"mark-particle" xml:"mark-particle,attr"`
}

// 指定表名
func (Battleroyalfieldeffectpouchmesh) TableName() string {
	return "BattleroyalfieldeffectpouchmeshData.xml"
}

// 指定版本
func (Battleroyalfieldeffectpouchmesh) TableVersion() string {
	return "0.2"
}

