package game

import (
	"bnszs-data/models"
)

// Attachment 模型
type Attachment struct {
	models.Record
	Alias        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	SkelIndex    AttachmentSkelIndex `bns:"skel-index;max:0;default:none" json:"skel-index" xml:"skel-index,attr"`
	BoneIndex    AttachmentBoneIndex `bns:"bone-index;max:0;default:none" json:"bone-index" xml:"bone-index,attr"`
	MeshId       string `bns:"mesh-id;max:256" json:"mesh-id" xml:"mesh-id,attr"`
	MeshCol      []string `bns:"mesh-col;repeat:3;max:256" json:"mesh-col" xml:"mesh-col,attr"`
	MeshAnimset  string `bns:"mesh-animset;max:256" json:"mesh-animset" xml:"mesh-animset,attr"`
	AttachShow   string `bns:"attach-show;max:256" json:"attach-show" xml:"attach-show,attr"`
	DetachShow   string `bns:"detach-show;max:256" json:"detach-show" xml:"detach-show,attr"`
}

// 指定表名
func (Attachment) TableName() string {
	return "AttachmentData.xml"
}

// 指定版本
func (Attachment) TableVersion() string {
	return "1.0"
}


// AttachmentSkelIndex 枚举类型定义
type AttachmentSkelIndex string

const (
	AttachmentSkelIndex_NONE AttachmentSkelIndex = "none"
	AttachmentSkelIndex_LAUNCHER_L AttachmentSkelIndex = "launcher-l"
)

func (t *AttachmentSkelIndex) UnmarshalText(text []byte) error {
	*t = AttachmentSkelIndex(string(text))
	return nil
}


// AttachmentBoneIndex 枚举类型定义
type AttachmentBoneIndex string

const (
	AttachmentBoneIndex_NONE AttachmentBoneIndex = "none"
	AttachmentBoneIndex_LAUNCHER_L AttachmentBoneIndex = "launcher-l"
)

func (t *AttachmentBoneIndex) UnmarshalText(text []byte) error {
	*t = AttachmentBoneIndex(string(text))
	return nil
}

