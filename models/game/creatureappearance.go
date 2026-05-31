package game

import (
	"bnszs-data/models"
)

// Creatureappearance 模型
type Creatureappearance struct {
	models.Record
	Alias                  string `bns:"alias;required:true;max:128" json:"alias" xml:"alias,attr"`
	Race                   models.RaceSeq `bns:"race;max:0;default:race-none" json:"race" xml:"race,attr"`
	Sex                    models.SexSeq `bns:"sex;max:0;default:sex-none" json:"sex" xml:"sex,attr"`
	FaceAnimSetName        string `bns:"face-anim-set-name;max:256" json:"face-anim-set-name" xml:"face-anim-set-name,attr"`
	AnimTreeName           string `bns:"anim-tree-name;max:256" json:"anim-tree-name" xml:"anim-tree-name,attr"`
	FaceMeshName           string `bns:"face-mesh-name;max:256" json:"face-mesh-name" xml:"face-mesh-name,attr"`
	BodyMeshName           string `bns:"body-mesh-name;max:256" json:"body-mesh-name" xml:"body-mesh-name,attr"`
	VoiceSetName           string `bns:"voice-set-name;max:256" json:"voice-set-name" xml:"voice-set-name,attr"`
	NpcDialogueSet         string `bns:"npc-dialogue-set;max:256" json:"npc-dialogue-set" xml:"npc-dialogue-set,attr"`
	AttachEffect           string `bns:"attach-effect;max:256" json:"attach-effect" xml:"attach-effect,attr"`
	BodyMaterialName       string `bns:"body-material-name;max:256" json:"body-material-name" xml:"body-material-name,attr"`
	FaceMaterialName       string `bns:"face-material-name;max:256" json:"face-material-name" xml:"face-material-name,attr"`
	Npcattach1             string `bns:"npcattach1;max:256" json:"npcattach1" xml:"npcattach1,attr"`
	Npcattach2             string `bns:"npcattach2;max:256" json:"npcattach2" xml:"npcattach2,attr"`
	NpcattachMaterial1     string `bns:"npcattach-material1;max:256" json:"npcattach-material1" xml:"npcattach-material1,attr"`
	NpcattachMaterial2     string `bns:"npcattach-material2;max:256" json:"npcattach-material2" xml:"npcattach-material2,attr"`
	EnablePhysbrst         bool `bns:"enable-physbrst;max:0;default:y" json:"enable-physbrst" xml:"enable-physbrst,attr"`
	PcCustomize            bool `bns:"pc-customize;max:0;default:n" json:"pc-customize" xml:"pc-customize,attr"`
	UniqueSoundcue         string `bns:"unique-soundcue;max:256" json:"unique-soundcue" xml:"unique-soundcue,attr"`
	UniqueSoundculldist    float32 `bns:"unique-soundculldist;max:0;default:0" json:"unique-soundculldist" xml:"unique-soundculldist,attr"`
	UniqueSoundfadetime    float32 `bns:"unique-soundfadetime;max:0;default:0" json:"unique-soundfadetime" xml:"unique-soundfadetime,attr"`
	UniqueDelaystoptime    float32 `bns:"unique-delaystoptime;max:0;default:5.0" json:"unique-delaystoptime" xml:"unique-delaystoptime,attr"`
	SoundAttenuationScale  float32 `bns:"sound-attenuation-scale;max:0;default:1.0" json:"sound-attenuation-scale" xml:"sound-attenuation-scale,attr"`
	SoundVolumeScale       float32 `bns:"sound-volume-scale;max:0;default:1.0" json:"sound-volume-scale" xml:"sound-volume-scale,attr"`
	Param8                 []int8 `bns:"param8;repeat:96;min:-128;max:127;default:0" json:"param8" xml:"param8,attr"`
	DecalRadius            float32 `bns:"decal-radius;max:0;default:1.0" json:"decal-radius" xml:"decal-radius,attr"`
}

// 指定表名
func (Creatureappearance) TableName() string {
	return "CreatureappearanceData.xml"
}

// 指定版本
func (Creatureappearance) TableVersion() string {
	return "1.0"
}

