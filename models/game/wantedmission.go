package game

import (
	"bnszs-data/models"
)

// Wantedmission 模型
type Wantedmission struct {
	models.Record
	Id                      int16 `bns:"id;key:true;required:true;min:-32768;max:30000" json:"id" xml:"id,attr"`
	Alias                   string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	TargetNpc               string `bns:"target-npc;required:true;max:0" json:"target-npc" xml:"target-npc,attr"`
	RewardItem              []string `bns:"reward-item;repeat:5;max:0" json:"reward-item" xml:"reward-item,attr"`
	RewardItemCount         []int16 `bns:"reward-item-count;repeat:5;max:32767;default:0" json:"reward-item-count" xml:"reward-item-count,attr"`
	Desc                    string `bns:"desc;max:0" json:"desc" xml:"desc,attr"`
	MeshUiNpcPosX           float32 `bns:"mesh-ui-npc-pos-x;max:0;default:-200" json:"mesh-ui-npc-pos-x" xml:"mesh-ui-npc-pos-x,attr"`
	MeshUiNpcPosY           float32 `bns:"mesh-ui-npc-pos-y;max:0;default:0" json:"mesh-ui-npc-pos-y" xml:"mesh-ui-npc-pos-y,attr"`
	MeshUiNpcPosZ           float32 `bns:"mesh-ui-npc-pos-z;max:0;default:70" json:"mesh-ui-npc-pos-z" xml:"mesh-ui-npc-pos-z,attr"`
	MeshUiNpcScale          float32 `bns:"mesh-ui-npc-scale;max:0;default:1" json:"mesh-ui-npc-scale" xml:"mesh-ui-npc-scale,attr"`
	MeshUiNpcIdleAnim       string `bns:"mesh-ui-npc-idle-anim;max:100" json:"mesh-ui-npc-idle-anim" xml:"mesh-ui-npc-idle-anim,attr"`
	MeshUiNpcActivatedAnim  string `bns:"mesh-ui-npc-activated-anim;max:100" json:"mesh-ui-npc-activated-anim" xml:"mesh-ui-npc-activated-anim,attr"`
	MeshUiNpcVoice          string `bns:"mesh-ui-npc-voice;max:256" json:"mesh-ui-npc-voice" xml:"mesh-ui-npc-voice,attr"`
	NpcWeaponId             string `bns:"npc-weapon-id;max:0" json:"npc-weapon-id" xml:"npc-weapon-id,attr"`
}

// 指定表名
func (Wantedmission) TableName() string {
	return "WantedmissionData.xml"
}

// 指定版本
func (Wantedmission) TableVersion() string {
	return "1.4"
}

