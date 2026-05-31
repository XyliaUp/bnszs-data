package game

import (
	"bnszs-data/models"
)

// LobbyPc 模型
type LobbyPc struct {
	models.Record
	Race                             models.RaceSeq `bns:"race;key:true;required:true;max:0" json:"race" xml:"race,attr"`
	Job                              models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
	Sex                              models.SexSeq `bns:"sex;key:true;required:true;max:0" json:"sex" xml:"sex,attr"`
	Category                         LobbyPcCategory `bns:"category;key:true;required:true;max:0" json:"category" xml:"category,attr"`
	AnimSet                          string `bns:"anim-set;max:256" json:"anim-set" xml:"anim-set,attr"`
	AdditionalAnimSet                string `bns:"additional-anim-set;max:256" json:"additional-anim-set" xml:"additional-anim-set,attr"`
	Appearance                       string `bns:"appearance;max:0" json:"appearance" xml:"appearance,attr"`
	SelectAnim                       string `bns:"select-anim;max:256" json:"select-anim" xml:"select-anim,attr"`
	IdleAnim                         string `bns:"idle-anim;max:256" json:"idle-anim" xml:"idle-anim,attr"`
	EquipHand                        string `bns:"equip_hand;max:0" json:"equip_hand" xml:"equip_hand,attr"`
	PcPos                            string `bns:"pc-pos;max:50" json:"pc-pos" xml:"pc-pos,attr"`
	CameraPos                        string `bns:"camera-pos;max:50" json:"camera-pos" xml:"camera-pos,attr"`
	CameraTarget                     string `bns:"camera-target;max:50" json:"camera-target" xml:"camera-target,attr"`
	SelectLobbyShow                  string `bns:"select-lobby-show;max:256" json:"select-lobby-show" xml:"select-lobby-show,attr"`
	CreateLobbyShow                  string `bns:"create-lobby-show;max:256" json:"create-lobby-show" xml:"create-lobby-show,attr"`
	CreateLobbyLevelsequence         string `bns:"create-lobby-levelsequence;max:256" json:"create-lobby-levelsequence" xml:"create-lobby-levelsequence,attr"`
	DuelLobbyShow                    string `bns:"duel-lobby-show;max:256" json:"duel-lobby-show" xml:"duel-lobby-show,attr"`
	DuelLobbyOtherShow               string `bns:"duel-lobby-other-show;max:256" json:"duel-lobby-other-show" xml:"duel-lobby-other-show,attr"`
	CustomizeLobbyIdleAnim           string `bns:"customize-lobby-idle-anim;max:256" json:"customize-lobby-idle-anim" xml:"customize-lobby-idle-anim,attr"`
	CustomizeLobbyEventShowTime      string `bns:"customize-lobby-event-show-time;min:-2147483647;default:0" json:"customize-lobby-event-show-time" xml:"customize-lobby-event-show-time,attr"`
	CustomizeLobbyEventShow1         string `bns:"customize-lobby-event-show1;max:256" json:"customize-lobby-event-show1" xml:"customize-lobby-event-show1,attr"`
	CustomizeLobbyEventShow2         string `bns:"customize-lobby-event-show2;max:256" json:"customize-lobby-event-show2" xml:"customize-lobby-event-show2,attr"`
	CustomizeLobbyEventShow3         string `bns:"customize-lobby-event-show3;max:256" json:"customize-lobby-event-show3" xml:"customize-lobby-event-show3,attr"`
	PreviewWorldCamHeightTransition  float32 `bns:"preview-world-cam-height-transition;max:0;default:180" json:"preview-world-cam-height-transition" xml:"preview-world-cam-height-transition,attr"`
	PreviewWorldCamMiddleTransition  float32 `bns:"preview-world-cam-middle-transition;max:0;default:180" json:"preview-world-cam-middle-transition" xml:"preview-world-cam-middle-transition,attr"`
	PreviewWorldCamFarLimitMin       float32 `bns:"preview-world-cam-far-limit-min;max:0;default:300" json:"preview-world-cam-far-limit-min" xml:"preview-world-cam-far-limit-min,attr"`
	PreviewWorldCamFarLimitMax       float32 `bns:"preview-world-cam-far-limit-max;max:0;default:700" json:"preview-world-cam-far-limit-max" xml:"preview-world-cam-far-limit-max,attr"`
	PreviewWorldCamFarHeight         float32 `bns:"preview-world-cam-far-height;max:0;default:72" json:"preview-world-cam-far-height" xml:"preview-world-cam-far-height,attr"`
	PreviewWorldCamMiddleHeight      float32 `bns:"preview-world-cam-middle-height;max:0;default:72" json:"preview-world-cam-middle-height" xml:"preview-world-cam-middle-height,attr"`
	PreviewWorldCamNearHeight        float32 `bns:"preview-world-cam-near-height;max:0;default:70" json:"preview-world-cam-near-height" xml:"preview-world-cam-near-height,attr"`
	PreviewWorldCamModulateFactor    float32 `bns:"preview-world-cam-modulate-factor;max:0;default:70" json:"preview-world-cam-modulate-factor" xml:"preview-world-cam-modulate-factor,attr"`
}

// 指定表名
func (LobbyPc) TableName() string {
	return "LobbyPcData.xml"
}

// 指定版本
func (LobbyPc) TableVersion() string {
	return "0.11"
}


// LobbyPcCategory 枚举类型定义
type LobbyPcCategory string

const (
	LobbyPcCategory_NONE LobbyPcCategory = "none"
	LobbyPcCategory_LOBBY LobbyPcCategory = "lobby"
	LobbyPcCategory_GUILD LobbyPcCategory = "guild"
)

func (t *LobbyPcCategory) UnmarshalText(text []byte) error {
	*t = LobbyPcCategory(string(text))
	return nil
}

