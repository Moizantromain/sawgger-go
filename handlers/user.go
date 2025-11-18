package handlers

import (
    "strconv"

    "swagger/models"
    "github.com/gin-gonic/gin"
    "golang.org/x/crypto/bcrypt"
    
    // Ajout de GORM
    "gorm.io/gorm" 
)

// NOTE: Tous les handlers acceptent maintenant 'db *gorm.DB' au lieu de *[]models.User

// @Summary Lister tous les utilisateurs
// @Tags users
// @Produce json
// @Success 200 {array} models.User
// @Security BearerAuth
// @Router /users [get]
func GetUsers(c *gin.Context, db *gorm.DB) {
    var users []models.User
    
    // Requête GORM pour trouver tous les utilisateurs
    if err := db.Find(&users).Error; err != nil {
        c.JSON(500, gin.H{"error": "Failed to retrieve users"})
        return
    }
    
    c.JSON(200, users)
}

// @Summary Créer un utilisateur
// @Tags users
// @Accept json
// @Produce json
// @Param user body models.User true "Utilisateur"
// @Success 201 {object} models.User
// @Security BearerAuth
// @Router /users [post]
// NOTE: 'lastID *int' n'est plus nécessaire car GORM gère l'auto-incrémentation
func CreateUser(c *gin.Context, db *gorm.DB) {
    var newUser models.User
    if err := c.ShouldBindJSON(&newUser); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }

    // Hashage du mot de passe
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newUser.Password), bcrypt.DefaultCost)
    if err != nil {
        c.JSON(500, gin.H{"error": "Failed to hash password"})
        return
    }
    newUser.Password = string(hashedPassword)
    
    // Création de l'utilisateur dans la base de données (l'ID est généré automatiquement)
    if err := db.Create(&newUser).Error; err != nil {
        // Gérer spécifiquement les erreurs d'unicité (Username ou Email)
        c.JSON(400, gin.H{"error": "Failed to create user, possible duplicate username/email"})
        return
    }
    
	// Effacer le mot de passe de l'objet avant de l'envoyer au client pour la sécurité
    newUser.Password = ""

    // Retourne l'objet utilisateur créé avec l'ID généré par la BDD
    c.JSON(201, newUser)
}

// @Summary Mettre à jour un utilisateur
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "ID"
// @Param user body models.User true "Utilisateur"
// @Success 200 {object} models.User
// @Security BearerAuth
// @Router /users/{id} [put]
func UpdateUser(c *gin.Context, db *gorm.DB) {
    idStr := c.Param("id")
    id, err := strconv.ParseUint(idStr, 10, 32)
    if err != nil {
        c.JSON(400, gin.H{"error": "Invalid user ID format"})
        return
    }

    var updatedData models.User
    if err := c.ShouldBindJSON(&updatedData); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }
    
    var existingUser models.User
    
    // 1. Trouver l'utilisateur existant par ID (GORM utilise le champ 'ID' par défaut)
    if result := db.First(&existingUser, id); result.Error != nil {
        if result.Error == gorm.ErrRecordNotFound {
            c.JSON(404, gin.H{"error": "User not found"})
            return
        }
        c.JSON(500, gin.H{"error": "Database error"})
        return
    }

    // 2. Mettre à jour les champs (sauf le mot de passe, géré séparément)
    existingUser.Username = updatedData.Username
    existingUser.Email = updatedData.Email
    existingUser.Role = updatedData.Role
    
    // Vous pouvez également gérer le hachage et la mise à jour du mot de passe ici si 'Password' est fourni

    // 3. Sauvegarder les modifications dans la base de données
    if err := db.Save(&existingUser).Error; err != nil {
        c.JSON(500, gin.H{"error": "Failed to update user"})
        return
    }

    c.JSON(200, existingUser)
}

// @Summary Supprimer un utilisateur
// @Tags users
// @Produce json
// @Param id path int true "ID"
// @Success 204
// @Security BearerAuth
// @Router /users/{id} [delete]
func DeleteUser(c *gin.Context, db *gorm.DB) {
    idStr := c.Param("id")
    
    // GORM peut supprimer directement par ID ou par objet
    // La suppression via GORM est une 'soft delete' par défaut (met à jour le champ DeletedAt)
    // si le modèle utilise gorm.Model.
    
    result := db.Delete(&models.User{}, idStr)

    if result.Error != nil {
        c.JSON(500, gin.H{"error": "Database error while deleting"})
        return
    }

    // Si aucune ligne n'a été affectée, l'utilisateur n'existait pas
    if result.RowsAffected == 0 {
        c.JSON(404, gin.H{"error": "User not found"})
        return
    }
    
    c.Status(204)
}