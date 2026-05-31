package game

import (
	"bnszs-data/models"
)

// Talksocial 模型
type Talksocial struct {
	models.Record
	Alias                  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name                   string `bns:"name;max:0" json:"name" xml:"name,attr"`
	UseAtDead              bool `bns:"use-at-dead;max:0;default:n" json:"use-at-dead" xml:"use-at-dead,attr"`
	UseAtExhaustion        bool `bns:"use-at-exhaustion;max:0;default:n" json:"use-at-exhaustion" xml:"use-at-exhaustion,attr"`
	UseAtRestoration       bool `bns:"use-at-restoration;max:0;default:n" json:"use-at-restoration" xml:"use-at-restoration,attr"`
	UseAtNotDead           bool `bns:"use-at-not-dead;max:0;default:y" json:"use-at-not-dead" xml:"use-at-not-dead,attr"`
	UseInChatInput         bool `bns:"use-in-chat-input;max:0;default:y" json:"use-in-chat-input" xml:"use-in-chat-input,attr"`
	UseAtEquipCostume      bool `bns:"use-at-equip-costume;max:0;default:n" json:"use-at-equip-costume" xml:"use-at-equip-costume,attr"`
	UseAtAchievementTitle  bool `bns:"use-at-achievement-title;max:0;default:n" json:"use-at-achievement-title" xml:"use-at-achievement-title,attr"`
	UseAtEquipSetitem      bool `bns:"use-at-equip-setitem;max:0;default:n" json:"use-at-equip-setitem" xml:"use-at-equip-setitem,attr"`
	UseAtEquipPaircostume  bool `bns:"use-at-equip-paircostume;max:0;default:n" json:"use-at-equip-paircostume" xml:"use-at-equip-paircostume,attr"`
	UseJob                 models.JobSeq `bns:"use-job;max:0;default:job-none" json:"use-job" xml:"use-job,attr"`
	UseAtEquipAccessory    bool `bns:"use-at-equip-accessory;max:0;default:n" json:"use-at-equip-accessory" xml:"use-at-equip-accessory,attr"`
	Msg                    string `bns:"msg;max:0" json:"msg" xml:"msg,attr"`
	MsgTarget              string `bns:"msg-target;max:0" json:"msg-target" xml:"msg-target,attr"`
	CanMove                bool `bns:"can-move;max:0;default:y" json:"can-move" xml:"can-move,attr"`
	CanSit                 bool `bns:"can-sit;max:0;default:y" json:"can-sit" xml:"can-sit,attr"`
	Duration               string `bns:"duration;max:900000;default:1000" json:"duration" xml:"duration,attr"`
	Show                   string `bns:"show;max:256" json:"show" xml:"show,attr"`
	ShowSimple             string `bns:"show-simple;max:256" json:"show-simple" xml:"show-simple,attr"`
	KunShow                string `bns:"kun-show;max:256" json:"kun-show" xml:"kun-show,attr"`
	GonMaleShow            string `bns:"gon-male-show;max:256" json:"gon-male-show" xml:"gon-male-show,attr"`
	GonFemaleShow          string `bns:"gon-female-show;max:256" json:"gon-female-show" xml:"gon-female-show,attr"`
	LynMaleShow            string `bns:"lyn-male-show;max:256" json:"lyn-male-show" xml:"lyn-male-show,attr"`
	LynFemaleShow          string `bns:"lyn-female-show;max:256" json:"lyn-female-show" xml:"lyn-female-show,attr"`
	JinMaleShow            string `bns:"jin-male-show;max:256" json:"jin-male-show" xml:"jin-male-show,attr"`
	JinFemaleShow          string `bns:"jin-female-show;max:256" json:"jin-female-show" xml:"jin-female-show,attr"`
	SocialModeGroupIndex   int8 `bns:"social-mode-group-index;max:8;default:0" json:"social-mode-group-index" xml:"social-mode-group-index,attr"`
	SocialModeSlotIndex    int8 `bns:"social-mode-slot-index;max:8;default:0" json:"social-mode-slot-index" xml:"social-mode-slot-index,attr"`
	Icon                   models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
	SummonedShow           []string `bns:"summoned-show;repeat:3;max:256" json:"summoned-show" xml:"summoned-show,attr"`
	CanRideVehicle         bool `bns:"can-ride-vehicle;max:0;default:n" json:"can-ride-vehicle" xml:"can-ride-vehicle,attr"`
}

// 指定表名
func (Talksocial) TableName() string {
	return "TalksocialData.xml"
}

// 指定版本
func (Talksocial) TableVersion() string {
	return "2.1"
}

