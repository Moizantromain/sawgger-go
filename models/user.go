package models

import (
    "time"         // Nécessaire pour CreatedAt et UpdatedAt
    "gorm.io/gorm" // Nécessaire pour gorm.DeletedAt
)

// User représente la structure d'un utilisateur dans la base de données.
type User struct {
    // Remplacement de gorm.Model par ses champs individuels :
    ID        uint           `json:"id" gorm:"primaryKey"`
    CreatedAt time.Time      `json:"-"`
    UpdatedAt time.Time      `json:"-"`
    DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
    
    // Vos champs d'utilisateur :
    Username  string `json:"username" binding:"required" gorm:"unique"`
    Email     string `json:"email" binding:"required" gorm:"unique"`
    Role      string `json:"role" binding:"required"`
    Password  string `json:"password" binding:"required"`
}

// LoginRequest est utilisé pour la requête de connexion
type LoginRequest struct {
    Username string `json:"username" binding:"required"`
    Password string `json:"password" binding:"required"`
}

// LoginResponse est utilisé pour la réponse de connexion
type LoginResponse struct {
    Token string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
}