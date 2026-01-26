package ws

import (
	"log"
	"math/rand"

	"github.com/sharmaurvik/Flags-Guesser.git/data"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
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

func removeClientFromSlice(queues []*models.Client, client *models.Client) []*models.Client {
	for i, c := range queues {
		if c.ID == client.ID {
			return append(queues[:i], queues[i+1:]...)
		}
	}
	log.Println("Client not found in the queue during removal:", client.ID)
	return queues
}
