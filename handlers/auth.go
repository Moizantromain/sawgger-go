package handlers

import (
    "time"
    "swagger/models"
    "github.com/gin-gonic/gin"
    jwt "github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"
    
    // Ajout de GORM
    "gorm.io/gorm" 
)

// @Summary Authentifier un utilisateur
// @Description Login pour obtenir un JWT
// @Tags auth
// @Accept json
// @Produce json
// @Param credentials body models.LoginRequest true "Identifiants"
// @Success 200 {object} models.LoginResponse
// @Router /login [post] 
// NOTE: La signature de la fonction a été modifiée pour accepter *gorm.DB
func Login(c *gin.Context, db *gorm.DB, jwtSigningKey []byte) { // <-- Signature modifiée ici
    var creds models.LoginRequest
    if err := c.ShouldBindJSON(&creds); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }

    var user models.User
    
    // Remplacement de la boucle sur le slice 'users' par une requête GORM
    result := db.Where("username = ?", creds.Username).First(&user)

    // Gestion des erreurs de base de données
    if result.Error == gorm.ErrRecordNotFound {
        // Utilisateur non trouvé
        c.JSON(401, gin.H{"error": "Invalid credentials"})
        return
    }
    if result.Error != nil {
        // Autre erreur de BDD
        c.JSON(500, gin.H{"error": "Database error while fetching user"})
        return
    }

    // Vérification du mot de passe
    if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(creds.Password)) != nil {
        c.JSON(401, gin.H{"error": "Invalid credentials"})
        return
    }

    // L'utilisateur est valide, génération du token
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
        "username": user.Username,
        "role":     user.Role,
        // Utilisation de user.ID comme identifiant si nécessaire, mais Username suffit ici
        "exp":      time.Now().Add(72 * time.Hour).Unix(),
    })

    tokenString, err := token.SignedString(jwtSigningKey) // <-- Utilisation de la clé JWT
    if err != nil {
        c.JSON(500, gin.H{"error": "Could not generate token"})
        return
    }

    c.JSON(200, models.LoginResponse{Token: tokenString})
}