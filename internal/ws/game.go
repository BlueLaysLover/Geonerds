package ws

import (
	"fmt"
	"log"
	"math/rand"
	"strings"
	"time"

	"github.com/sharmaurvik/Flags-Guesser.git/data"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func StartGame(roomCode string) *models.GameSession {

	questions := LoadFlagQuestions()
	log.Println(questions)
	return &models.GameSession{
		ID: primitive.NewObjectID(),
		RoomCode:    roomCode,
		Questions: questions,
		Answers:   make(map[string][]int),
		Scores:    make(map[string]int),
		StartedAt: time.Now(),
	}
}

func LoadFlagQuestions() []models.FlagQuestion {
	// mock function will create one question per call? or generate 15 at once ? 
	// get the country code data and integrate it with the publicly available country flags api 
	// with the country code data , correct answer pata hai , now select 3 random countries 
	// and make it array of options and shuffle it 
	// note down the correct index 
	// but do i need id of this flag question ? 


	const questionsPerRoom = 15
	questions := make([]models.FlagQuestion, 0, questionsPerRoom)
	
	rand.Seed(time.Now().UnixNano())
	
	// Keep track of used countries to avoid duplicates
	usedCountries := make(map[string]bool)
	
	for i := 0; i < questionsPerRoom; i++ {
		// Select a random country that hasn't been used
		var correctCountry models.Country
		for {
			correctCountry = data.Countries[rand.Intn(len(data.Countries))]
			if !usedCountries[correctCountry.Code] {
				usedCountries[correctCountry.Code] = true
				break
			}
		}
		
		// Generate 3 random incorrect options
		incorrectOptions := GenerateIncorrectOptions(correctCountry, usedCountries, 3)
		
		// Create options array with correct answer
		options := []string{correctCountry.Name}
		options = append(options, incorrectOptions...)
		
		// Shuffle options and find correct index
		correctIndex := ShuffleAndGetCorrectIndex(options, correctCountry.Name)
		
		// Create flag URL (using flagcdn.com as example)
		flagURL := fmt.Sprintf("https://flagcdn.com/w320/%s.png", strings.ToLower(correctCountry.Code))
		
		question := models.FlagQuestion{
			FlagImageURL: flagURL,
			Options:      options,
			CorrectIndex: correctIndex,
			CountryCode:  correctCountry.Code,
		}
		
		questions = append(questions, question)


		// should I send the id of the question and correct index to redis too for fast checking 
		// or wait , note down the correctindexes and maintain a global state of the index of question the 
		// user is attempting ? but different players , can have different indexes , so wait

		// the only thing i am saving onto redis is 
		//   roomcode : [1,2,1,0...] list of correct indexes...
		// but to know which index of answer to validate ? client se fir answer mai 
		// RoomCode , Index of question  , and khudka attempting index hmm
		// but what if client side sends answer of previous attempted question?
		// need to get index tracking server side also 
	}
	return questions
}














