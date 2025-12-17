package validator

import "github.com/VBorisof/quest-system/data"

// Validate finds a quest with a given ID,
// and validates whether the given user
// has completed the quest.
// If the quest hasn't been found, or the quest is not
// completed, returns (0, false).
// Otherwise, returns (n, true) where n is the number of points
// to claim for quest completion.
func Validate(questId string, user data.User) (int64, bool) {
	quest, found := data.GetQuestById(questId)
	if !found {
		return 0, false
	}

	switch quest.QuestType {
	case data.DailyCheckIn:
		// Do session validation for userId
		break
	case data.SocialsConnected:
		// Do socials validation for userId
		break
	case data.SecretCollected:
		// See if secret collected for userId
		break
	}

	return quest.Points, true
}
