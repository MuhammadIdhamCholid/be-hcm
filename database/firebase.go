package database

import (
	"context"
	"fmt"
	"log"
	"os"

	"hcmosi-backend/config"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"
)

var (
	FirebaseApp *firebase.App
	FirebaseAuthClient *auth.Client
)


func InitFirebase() {
	cfg := config.Cfg
	credPath := cfg.FirebasePath
	
	if _, err := os.Stat(credPath); os.IsNotExist(err) {
		log.Fatalf("firebase credential not found: %s", credPath)
	}
	
	opt := option.WithCredentialsFile(credPath)
	app, err := firebase.NewApp(context.Background(), nil, opt)
	if err != nil {
		log.Fatalf("failed to init firebase: %v", err)
	}
	FirebaseApp = app
	
	fmt.Println("✅ Firebase initialized successfully")
}

func InitFirebaseAuth() {
	var err error
	FirebaseAuthClient, err = FirebaseApp.Auth(context.Background())
	if err != nil {
		log.Fatalf("failed to initialize Firebase Auth client: %v", err)
	}
	fmt.Println("✅ Firebase Auth client initialized successfully")
}
