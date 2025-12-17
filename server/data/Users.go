package data

type User struct {
	UserId        string
	WalletAddress string
}

// Simulated User data store
var _users = []User{
	{UserId: "1", WalletAddress: "123"},
	{UserId: "2", WalletAddress: "256"},
	{UserId: "3", WalletAddress: "789"},
}

func GetUserById(userId string) (User, bool) {
	for _, u := range _users {
		if u.UserId == userId {
			return u, true
		}
	}
	return User{}, false
}
