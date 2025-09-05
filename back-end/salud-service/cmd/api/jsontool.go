package main

import "go.mongodb.org/mongo-driver/bson/primitive"

// User representa un usuario en MongoDB
type User struct {
    ID    primitive.ObjectID `bson:"_id,omitempty" json:"id"`
    Name  string             `bson:"name" json:"name"`
    Email string             `bson:"email" json:"email"`
    Clasificacion string `bson:"clasificacion,omitempty" json:"clasificacion,omitempty"`
    Regimen       string `bson:"regimen,omitempty" json:"regimen,omitempty"`
    
}

// Variables para pasar a templates
type PageVariables struct {
	Title string
}
