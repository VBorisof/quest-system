package data

type QuestType string

const (
	DailyCheckIn     QuestType = "DAILY_CHECK_IN"
	SocialsConnected QuestType = "SOCIALS_CONNECTED"
	SecretCollected  QuestType = "SECRET_COLLECTED"
)

type Quest struct {
	QuestId   string
	QuestType QuestType
	Points    int64
}

// Simulated quest data store.
var _quests = []Quest{
	{QuestId: "1", QuestType: DailyCheckIn, Points: 10},
	{QuestId: "2", QuestType: DailyCheckIn, Points: 20},
	{QuestId: "3", QuestType: SocialsConnected, Points: 15},
	{QuestId: "4", QuestType: SecretCollected, Points: 100},
}

func GetQuestById(questId string) (Quest, bool) {
	for _, q := range _quests {
		if q.QuestId == questId {
			return q, true
		}
	}
	return Quest{}, false
}
