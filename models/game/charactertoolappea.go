package game

import (
	"bnszs-data/models"
)

// Charactertoolappea 模型
type Charactertoolappea struct {
	models.Record
	Alias                  string `bns:"alias;max:128" json:"alias" xml:"alias,attr"`
	Name                   string `bns:"name;max:128" json:"name" xml:"name,attr"`
	Group                  string `bns:"group;max:256" json:"group" xml:"group,attr"`
	FileName               string `bns:"file-name;max:256" json:"file-name" xml:"file-name,attr"`
	AnimSet                string `bns:"anim-set;max:256" json:"anim-set" xml:"anim-set,attr"`
	FaceAnimSet            string `bns:"face-anim-set;max:256" json:"face-anim-set" xml:"face-anim-set,attr"`
	NpcVoiceSet            string `bns:"npc-voice-set;max:256" json:"npc-voice-set" xml:"npc-voice-set,attr"`
	NpcDialogueSet         string `bns:"npc-dialogue-set;max:256" json:"npc-dialogue-set" xml:"npc-dialogue-set,attr"`
	ChangeMaterialName     []string `bns:"change-material-name;repeat:2;max:256" json:"change-material-name" xml:"change-material-name,attr"`
	BodyMaterialName       string `bns:"body-material-name;max:256" json:"body-material-name" xml:"body-material-name,attr"`
	Race                   models.RaceSeq `bns:"race;max:0;default:0" json:"race" xml:"race,attr"`
	Sex                    models.SexSeq `bns:"sex;max:0;default:0" json:"sex" xml:"sex,attr"`
	Job                    models.JobSeq `bns:"job;max:0;default:0" json:"job" xml:"job,attr"`
	PcType                 CharactertoolappeaPcType `bns:"pc-type;max:0;default:0" json:"pc-type" xml:"pc-type,attr"`
	LegType                CharactertoolappeaLegType `bns:"leg-type;max:0;default:0" json:"leg-type" xml:"leg-type,attr"`
	SubMaterialName        []string `bns:"sub-material-name;repeat:10;max:256" json:"sub-material-name" xml:"sub-material-name,attr"`
	AttachEffect           string `bns:"attach-effect;max:256" json:"attach-effect" xml:"attach-effect,attr"`
	UniqueSoundcue         string `bns:"unique-soundcue;max:256" json:"unique-soundcue" xml:"unique-soundcue,attr"`
	UniqueSoundculldist    float32 `bns:"unique-soundculldist;max:0;default:0" json:"unique-soundculldist" xml:"unique-soundculldist,attr"`
	UniqueSoundfadetime    float32 `bns:"unique-soundfadetime;max:0;default:0" json:"unique-soundfadetime" xml:"unique-soundfadetime,attr"`
	UniqueDelaystoptime    float32 `bns:"unique-delaystoptime;max:0;default:5.0" json:"unique-delaystoptime" xml:"unique-delaystoptime,attr"`
	SoundAttenuationScale  float32 `bns:"sound-attenuation-scale;max:0;default:1.0" json:"sound-attenuation-scale" xml:"sound-attenuation-scale,attr"`
	SoundVolumeScale       float32 `bns:"sound-volume-scale;max:0;default:1.0" json:"sound-volume-scale" xml:"sound-volume-scale,attr"`
	DecalRadius            float32 `bns:"decal-radius;max:0;default:1.0" json:"decal-radius" xml:"decal-radius,attr"`
	EnablePhysbrst         bool `bns:"enable-physbrst;max:0;default:y" json:"enable-physbrst" xml:"enable-physbrst,attr"`
	PcCustomize            bool `bns:"pc-customize;max:0;default:n" json:"pc-customize" xml:"pc-customize,attr"`
	Npcattach              []string `bns:"npcattach;repeat:2;max:128" json:"npcattach" xml:"npcattach,attr"`
	NpcattachMaterial      []string `bns:"npcattach-material;repeat:2;max:256" json:"npcattach-material" xml:"npcattach-material,attr"`
	MeshVoiceRef           []string `bns:"mesh-voice-ref;repeat:10;max:0" json:"mesh-voice-ref" xml:"mesh-voice-ref,attr"`
	ColorRef               []string `bns:"color-ref;repeat:9;max:0" json:"color-ref" xml:"color-ref,attr"`
	Scalar                 []float32 `bns:"scalar;repeat:13;max:0;default:0" json:"scalar" xml:"scalar,attr"`
	FaceImage              []string `bns:"face-image;repeat:8;max:0" json:"face-image" xml:"face-image,attr"`
	FaceCustomValue        []float32 `bns:"face-custom-value;repeat:32;max:0;default:0" json:"face-custom-value" xml:"face-custom-value,attr"`
	BodyCustomValue        []float32 `bns:"body-custom-value;repeat:30;max:0;default:0" json:"body-custom-value" xml:"body-custom-value,attr"`
	ScaleValue             float32 `bns:"scale-value;max:0;default:0" json:"scale-value" xml:"scale-value,attr"`
	GuildFactor            []int8 `bns:"guild-factor;repeat:28;min:-128;max:127;default:0" json:"guild-factor" xml:"guild-factor,attr"`
	PersonalCostumeFactor  []int8 `bns:"personal-costume-factor;repeat:13;min:-128;max:127;default:0" json:"personal-costume-factor" xml:"personal-costume-factor,attr"`
}

// 指定表名
func (Charactertoolappea) TableName() string {
	return "CharactertoolappeaData.xml"
}

// 指定版本
func (Charactertoolappea) TableVersion() string {
	return "0.30"
}


// CharactertoolappeaPcType 枚举类型定义
type CharactertoolappeaPcType string

const (
	CharactertoolappeaPcType_PC CharactertoolappeaPcType = "pc"
	CharactertoolappeaPcType_NONE_PC CharactertoolappeaPcType = "none-pc"
	CharactertoolappeaPcType_NONE_PC_CUSTOMIZABLE CharactertoolappeaPcType = "none-pc-customizable"
)

func (t *CharactertoolappeaPcType) UnmarshalText(text []byte) error {
	*t = CharactertoolappeaPcType(string(text))
	return nil
}


// CharactertoolappeaLegType 枚举类型定义
type CharactertoolappeaLegType string

const (
	CharactertoolappeaLegType_PC_LEG2 CharactertoolappeaLegType = "pc_leg2"
	CharactertoolappeaLegType_NPC_LEG2 CharactertoolappeaLegType = "npc_leg2"
	CharactertoolappeaLegType_NPC_INV_LEG2 CharactertoolappeaLegType = "npc_inv_leg2"
	CharactertoolappeaLegType_LEG4 CharactertoolappeaLegType = "leg4"
	CharactertoolappeaLegType_NORMAL_LEG4 CharactertoolappeaLegType = "normal_leg4"
)

func (t *CharactertoolappeaLegType) UnmarshalText(text []byte) error {
	*t = CharactertoolappeaLegType(string(text))
	return nil
}

