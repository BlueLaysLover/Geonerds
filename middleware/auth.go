package middleware

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/sharmaurvik/Flags-Guesser.git/data"
)



func AuthMiddleware (next http.Handler) http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter , r *http.Request){

		
		if data.App == nil{
			log.Println("Firebase not initialized")
			return 			
		}

		authHeader := r.Header.Get("Authorization")

		tokenString := strings.TrimSpace(strings.TrimPrefix(authHeader , "Bearer "))

		ctx := context.Background()

		client ,err :=data.App.Auth(ctx)
		if err!=nil{
			http.Error(w , "Internal Server Error " , http.StatusInternalServerError)
			return 
		}

		if client==nil{
			http.Error(w ,"Internal Server Error " , http.StatusInternalServerError)
			return
		}

		token , err := client.VerifyIDToken(ctx , tokenString)

		if err!=nil{
			http.Error(w , "Unauthorized , maybe token expired login again please " , http.StatusBadRequest)
			return

		}
		



		// if the code is reaching here meaning , legit ig , save user info in the context chain

		ctx = context.WithValue(r.Context() , "uid" , token.UID)

		ctx = context.WithValue(r.Context() , "userEmail" , token.Claims["email"])


	})
}