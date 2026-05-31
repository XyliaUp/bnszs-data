package game

import (
	"bnszs-data/models"
)

// GuideMovie 模型
type GuideMovie struct {
	models.Record
	Id                      int32 `bns:"id;key:true;required:true;min:-2147483647" json:"id" xml:"id,attr"`
	Category                GuideMovieCategory `bns:"category;max:0;default:none" json:"category" xml:"category,attr"`
	Title                   string `bns:"title;max:0" json:"title" xml:"title,attr"`
	ActivationLevel         int8 `bns:"activation-level;max:100;default:0" json:"activation-level" xml:"activation-level,attr"`
	ActivationMasteryLevel  int8 `bns:"activation-mastery-level;max:100;default:0" json:"activation-mastery-level" xml:"activation-mastery-level,attr"`
	UseNoticeHud            bool `bns:"use-notice-hud;max:0;default:n" json:"use-notice-hud" xml:"use-notice-hud,attr"`
	Message                 string `bns:"message;max:0" json:"message" xml:"message,attr"`
	MovieUrl                string `bns:"movie-url;max:256" json:"movie-url" xml:"movie-url,attr"`
	GuideMovieLevel         GuideMovieLevel `bns:"level" json:"level" xml:"level"`
	GuideMovieQuest         GuideMovieQuest `bns:"quest" json:"quest" xml:"quest"`
	GuideMovieEnterZone     GuideMovieEnterZone `bns:"enter-zone" json:"enter-zone" xml:"enter-zone"`
	GuideMovieDungeon       GuideMovieDungeon `bns:"dungeon" json:"dungeon" xml:"dungeon"`
}

// 指定表名
func (GuideMovie) TableName() string {
	return "GuideMovieData.xml"
}

// 指定版本
func (GuideMovie) TableVersion() string {
	return "0.3"
}


// GuideMovieCategory 枚举类型定义
type GuideMovieCategory string

const (
	GuideMovieCategory_NONE GuideMovieCategory = "none"
	GuideMovieCategory_CATEGORY1 GuideMovieCategory = "category1"
	GuideMovieCategory_CATEGORY2 GuideMovieCategory = "category2"
	GuideMovieCategory_CATEGORY3 GuideMovieCategory = "category3"
	GuideMovieCategory_CATEGORY4 GuideMovieCategory = "category4"
	GuideMovieCategory_CATEGORY5 GuideMovieCategory = "category5"
	GuideMovieCategory_CATEGORY6 GuideMovieCategory = "category6"
	GuideMovieCategory_CATEGORY7 GuideMovieCategory = "category7"
	GuideMovieCategory_CATEGORY8 GuideMovieCategory = "category8"
	GuideMovieCategory_CATEGORY9 GuideMovieCategory = "category9"
	GuideMovieCategory_CATEGORY10 GuideMovieCategory = "category10"
)

func (t *GuideMovieCategory) UnmarshalText(text []byte) error {
	*t = GuideMovieCategory(string(text))
	return nil
}


// GuideMovieLevel 子结构
type GuideMovieLevel struct {
	NormalLevel   int8 `bns:"normal-level;max:100;default:0" json:"normal-level" xml:"normal-level,attr"`
	MasteryLevel  int8 `bns:"mastery-level;max:100;default:0" json:"mastery-level" xml:"mastery-level,attr"`
	AccountLevel  int8 `bns:"account-level;max:100;default:0" json:"account-level" xml:"account-level,attr"`
}

// GuideMovieQuest 子结构
type GuideMovieQuest struct {
	AcquireQuestId   string `bns:"acquire-quest-id;max:0" json:"acquire-quest-id" xml:"acquire-quest-id,attr"`
	CompleteQuestId  string `bns:"complete-quest-id;max:0" json:"complete-quest-id" xml:"complete-quest-id,attr"`
}

// GuideMovieEnterZone 子结构
type GuideMovieEnterZone struct {
	Zone  string `bns:"zone;required:true;max:0" json:"zone" xml:"zone,attr"`
}

// GuideMovieDungeon 子结构
type GuideMovieDungeon struct {
	Cave                 string `bns:"cave;max:0" json:"cave" xml:"cave,attr"`
	Dungeon              string `bns:"dungeon;max:0" json:"dungeon" xml:"dungeon,attr"`
	RaidDungeon          string `bns:"raid-dungeon;max:0" json:"raid-dungeon" xml:"raid-dungeon,attr"`
	BossChallenge        string `bns:"boss-challenge;max:0" json:"boss-challenge" xml:"boss-challenge,attr"`
	DuelBotChallenge     string `bns:"duel-bot-challenge;max:0" json:"duel-bot-challenge" xml:"duel-bot-challenge,attr"`
	DuelBotTrainingRoom  string `bns:"duel-bot-training-room;max:0" json:"duel-bot-training-room" xml:"duel-bot-training-room,attr"`
	TendencyField        string `bns:"tendency-field;max:0" json:"tendency-field" xml:"tendency-field,attr"`
	SimpleField          string `bns:"simple-field;max:0" json:"simple-field" xml:"simple-field,attr"`
	TimeLimitField       string `bns:"time-limit-field;max:0" json:"time-limit-field" xml:"time-limit-field,attr"`
}
