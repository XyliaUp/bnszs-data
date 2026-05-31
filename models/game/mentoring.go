package game

import (
	"bnszs-data/models"
)

// Mentoring 模型
type Mentoring struct {
	models.Record
	Version                     int16 `bns:"version;key:true;required:true;min:1;max:1000" json:"version" xml:"version,attr"`
	Alias                       string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Enable                      bool `bns:"enable;required:true;max:0" json:"enable" xml:"enable,attr"`
	Name                        string `bns:"name;max:0" json:"name" xml:"name,attr"`
	Text                        string `bns:"text;max:0" json:"text" xml:"text,attr"`
	MaxMenteeCount              int8 `bns:"max-mentee-count;required:true;min:1;max:10" json:"max-mentee-count" xml:"max-mentee-count,attr"`
	FirstQuestId                string `bns:"first-quest-id;required:true;max:0" json:"first-quest-id" xml:"first-quest-id,attr"`
	LastQuestId                 string `bns:"last-quest-id;required:true;max:0" json:"last-quest-id" xml:"last-quest-id,attr"`
	LimitFinishCount            int8 `bns:"limit-finish-count;required:true;max:10" json:"limit-finish-count" xml:"limit-finish-count,attr"`
	MentorLevel                 int8 `bns:"mentor-level;min:1;max:127;default:1" json:"mentor-level" xml:"mentor-level,attr"`
	MentorMasteryLevel          int8 `bns:"mentor-mastery-level;max:100;default:0" json:"mentor-mastery-level" xml:"mentor-mastery-level,attr"`
	MentorCompletedQuest        string `bns:"mentor-completed-quest;max:0" json:"mentor-completed-quest" xml:"mentor-completed-quest,attr"`
	MentorCompletedAchievement  string `bns:"mentor-completed-achievement;max:0" json:"mentor-completed-achievement" xml:"mentor-completed-achievement,attr"`
	MenteeLevel                 int8 `bns:"mentee-level;min:1;max:127;default:1" json:"mentee-level" xml:"mentee-level,attr"`
	MenteeMasteryLevel          int8 `bns:"mentee-mastery-level;max:100;default:0" json:"mentee-mastery-level" xml:"mentee-mastery-level,attr"`
	MenteeCompletedQuest        string `bns:"mentee-completed-quest;max:0" json:"mentee-completed-quest" xml:"mentee-completed-quest,attr"`
	MenteeCompletedAchievement  string `bns:"mentee-completed-achievement;max:0" json:"mentee-completed-achievement" xml:"mentee-completed-achievement,attr"`
}

// 指定表名
func (Mentoring) TableName() string {
	return "MentoringData.xml"
}

// 指定版本
func (Mentoring) TableVersion() string {
	return "0.3"
}

