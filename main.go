
// @title API DevOps Exemple
// @version 1.0
// @description Une API Go avec Swagger UI

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization


// @contact.name   Romain Moizant
// @contact.url https://zento.fr
// @contact.email romain.moizant@zento.fr

// @host localhost:8080
// @BasePath /api/v1

package main

import (
    "log"
    "github.com/gin-gonic/gin"
    "swagger/models"
    "swagger/handlers"
    "swagger/middleware"
    swaggerFiles "github.com/swaggo/files"
    ginSwagger "github.com/swaggo/gin-swagger"
    "golang.org/x/crypto/bcrypt"
    _ "swagger/docs"
    
    // Ajout GORM et SQLite
    "gorm.io/gorm"
    "gorm.io/driver/sqlite"
)

// Déclaration globale de la base de données
var DB *gorm.DB
// 1. Déclarez la variable de clé JWT
var JWTSecretKey = []byte("mysecretkey") // A REMPLACER PAR L'APPEL AU VAULT

// initDB initialise la connexion à la base de données et effectue la migration.
func initDB() {
    var err error
    
    // Connexion à SQLite. Le fichier 'user_api.db' sera créé s'il n'existe pas.
    DB, err = gorm.Open(sqlite.Open("user_api.db"), &gorm.Config{})
    if err != nil {
        log.Fatalf("Échec de la connexion à la base de données: %v", err)
    }

    // Migration automatique du schéma (crée la table 'users' si elle n'existe pas)
    DB.AutoMigrate(&models.User{})

    // Insertion de l'utilisateur admin s'il n'existe pas (initialisation)
    var user models.User
    // Vérifie si un utilisateur avec le nom 'admin' existe déjà
    result := DB.Where("username = ?", "admin").First(&user)
    
    if result.Error == gorm.ErrRecordNotFound {
        log.Println("Création de l'utilisateur admin initial...")
        hashedPwd, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
        adminUser := models.User{
            Username: "admin", 
            Email: "admin@example.com", 
            Role: "admin", 
            Password: string(hashedPwd),
        }
        
        DB.Create(&adminUser)
    } else if result.Error != nil {
        log.Fatalf("Erreur lors de la vérification de l'utilisateur admin: %v", result.Error)
    } else {
        log.Println("L'utilisateur admin existe déjà.")
    }
}


func main() {
    // Initialiser la BDD avant de démarrer le serveur
    initDB()

    r := gin.Default()

    // Swagger
    r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

    // Login public -> Passe l'objet DB au lieu du slice users
    r.POST("/api/v1/login", func(c *gin.Context) { handlers.Login(c, DB) })

    // API group sécurisé
    api := r.Group("/api/v1", middleware.AuthMiddlewareJWT(JWTSecretKey))

    // Les handlers passent l'objet DB
    api.GET("/users", middleware.RoleMiddleware("admin"), func(c *gin.Context) { handlers.GetUsers(c, DB) })
    // NOTE: lastID n'est plus nécessaire car GORM gère les IDs
    api.POST("/users", middleware.RoleMiddleware("admin"), func(c *gin.Context) { handlers.CreateUser(c, DB) }) 
    api.PUT("/users/:id", middleware.RoleMiddleware("admin"), func(c *gin.Context) { handlers.UpdateUser(c, DB) })
    api.DELETE("/users/:id", middleware.RoleMiddleware("admin"), func(c *gin.Context) { handlers.DeleteUser(c, DB) })

    api.GET("/hello", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "Hello secured API"})
    })

    r.Run(":8080")
}