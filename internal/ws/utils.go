package ws

import (
	"errors"
	"math/rand"
	"sync"

	"github.com/sharmaurvik/Flags-Guesser.git/data"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
)



const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func GenerateRoomCode(length int) string {
	code := make([]byte, length)
	for i := range code {
		code[i] = charset[rand.Intn(len(charset))]
	}
	return string(code)
}

// UTILS FOR FLAG-GUESSER , BAAD MAI AUR GAMES ADD KARNE PADE ,cleaning of code #dalit
// Helper function to generate incorrect options
func GenerateIncorrectOptions(correctCountry models.Country, usedCountries map[string]bool, count int) []string {
	var options []string
	attempts := 0
	maxAttempts := len(data.Countries) * 2
	
	for len(options) < count && attempts < maxAttempts {
		randomCountry := data.Countries[rand.Intn(len(data.Countries))]
		
		// Skip if it's the correct country or already used
		if randomCountry.Code != correctCountry.Code && !usedCountries[randomCountry.Code] {
			options = append(options, randomCountry.Name)
			usedCountries[randomCountry.Code] = true
		}
		attempts++
	}
	
	return options
}
// Helper function to shuffle options and return correct index
func ShuffleAndGetCorrectIndex(options []string, correctAnswer string) int {
	// Fisher-Yates shuffle
	for i := len(options) - 1; i > 0; i-- {
		j := rand.Intn(i + 1)
		options[i], options[j] = options[j], options[i]
	}
	
	// Find the correct index after shuffling
	for i, option := range options {
		if option == correctAnswer {
			return i
		}
	}
	
	return 0 // Fallback (shouldn't happen)
}



func CreatePrivateRoom(creatorID * primitive.ObjectID , creator * models.Client)*models.GameRoom{
	code:= GenerateRoomCode(4)

	room:= &models.GameRoom{
		Code: code,
		Players: []*models.Client{creator},
		MaxPlayers: 5,
		CreatorID: *creatorID,
		IsPrivate: true,
		Status: "waiting",
	}

	Hub.mu.Lock()
	Hub.PrivateRooms[code] = room
	Hub.mu.Unlock()


	return room 
}


func JoinPrivateRoom(client *models.Client , code string) error{

	Hub.mu.RLock()
	room , exists := Hub.PrivateRooms[code]
	Hub.mu.RUnlock()


	if !exists || len(room.Players)==5{
		return errors.New("Cannot Join Room")

	}

	Hub.mu.Lock()
	defer Hub.mu.Unlock()

	if len(room.Players) ==5 {
		return errors.New("Room is Full")
	}

	room.Players= append(room.Players, client)
	return nil 
}


var PublicRoomsMu sync.RWMutex

func JoinRandomRoom(client *models.Client)*models.GameRoom{
	
	PublicRoomsMu.Lock()
	defer PublicRoomsMu.Unlock()


	for _ , room:= range Hub.PublicRooms{
		if room.Status=="waiting" && len(room.Players) < room.MaxPlayers{
			
			room.Players = append(room.Players , client)
			return room

		}
	}

	// if no available rooms then create a random room 

	code := GenerateRoomCode(4)
	room := &models.GameRoom{
		Code: code,
		Players: []*models.Client{client},
		MaxPlayers: 5,
		IsPrivate: false,
	}

	Hub.PublicRooms[code] = room

	return room
	
}