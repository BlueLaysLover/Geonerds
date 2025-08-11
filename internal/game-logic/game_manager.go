package gamelogic

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/sharmaurvik/Flags-Guesser.git/internal/models"
)



var rdb * redis.Client
var ctx = context.Background()

func StoreGameQuestion(roomcode string , question models.FlagQuestion) error{

	questionJSON , err := json.Marshal(question)
	if err!=nil{
		return fmt.Errorf("failed to marshal question to JSON")

	}



	// now store this json string in redis 
	// set expiration time , 5 mins ig ? 

	err = rdb.Set(ctx , key, questionJSON , time.Minute*5).Err()
	if err!= nil{
		return fmt.Errorf("Failed to store question in Redis")
	}

	log.Println("Stored question for room %s in Redis" , roomcode)

	return nil 

}
// implement this storegamequestion in the utils functions wheere question is generated 
// 





// GetGameQuestion retrieves a specific game question from redis 
func GetGameQuestion(roomcode string , questionNumber int ) (*models.FlagQuestion , error){

	// get the questionJSON string from redis 
	questionJSON , err := rdb.Get(ctx , key).Result()

	if err==redis.Nil{
		return nil , fmt.Errorf("question for room : %s not found in Redis" , roomcode)

	}else if err!=nil {
		return nil , fmt.Errorf("Failed to retrieve question from Redis ")

	}


	// deserialize the json string back into flagquestion struct 

	var question models.FlagQuestion

	err = json.Unmarshal([]byte(questionJSON) , &question)

	if err!=nil{
		return nil , fmt.Errorf("Failed to unmarshal the json ")

	}

	log.Println("Retrieved question for room %s " , roomcode )
	return &question , redis.Nil



}



func SendQuestionToClient(client *models.Client , roomcode string , currentQuestionNumber int ){
	question , err:= GetGameQuestion(roomcode , currentQuestionNumber)
	
	if err!=nil{
		log.Printf("Error getting question for client %s : %v " , client.UserID , err)
		return 
	}


	// now this question contains everything , even the part which i dont want to send to the client 

	clientQuestion := struct{
		FlagImageUrl string `json:"flagimageurl"`
		Options 	[]string  `json:"options"`
		QuestionNumber int 		`json:"questionNumber"`
	
	}{
		// will come back to this error later on 
		FlagImageUrl:question.FlagImageURL,
		Options: question.Options,
		QuestionNumber: currentQuestionNumber,
	}


	// now send this question one by one to the client , 
	log.Println("Sending question %d to client %v " , currentQuestionNumber , client.UserID)
	// send the clientquestion that just got loaded to the client 
	// here 




}



func VerifyClientAnswer(client *models.Client , roomcode string , submittedIndex int, currentQuestionNumber int ) bool {

	// get the question data first 
	question , err := GetGameQuestion(roomcode , currentQuestionNumber)
	if err != nil {
		// i think i need to do some login changes to get the client.username of useremail or stuff like that 
		log.Printf("Error verifying the answer for client %s "  , client.UserID.Hex())
		return false	
	}

	isCorrect := submittedIndex== question.CorrectIndex

	if isCorrect{
		log.Printf("Client answered correctly")
		// update the players score , oh wait i am not scoring anything in redis about scores .. 

	}else{
		log.Printf("Galat jawab  ")	
		// do something else  ?? 
	}

	return isCorrect


}



// now to maintain player score 
// skip this first , get basic login details and some models changes first , and then redis 


const scoreKeyPrefix = "game:room_scores"