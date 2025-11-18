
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

	// Nouveaux imports pour Vault
	"github.com/hashicorp/vault/api"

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
var JWTSecretKey []byte // A REMPLACER PAR L'APPEL AU VAULT

func initVault() {
	// 1. Configuration du client Vault
	// Le client utilise les variables d'environnement VAULT_ADDR et VAULT_TOKEN
	// (VAULT_ADDR=http://127.0.0.1:8200 et VAULT_TOKEN=s.YOUR_ROOT_TOKEN)
	config := api.DefaultConfig()

	client, err := api.NewClient(config)
	if err != nil {
		log.Fatalf("Échec de la création du client Vault: %v", err)
	}

	// 2. Lecture du Secret
	// Modifiez ce chemin si votre clé n'est pas stockée ici
	const secretPath = "secret/data/jwt-signing-key" 
	
	secret, err := client.Logical().Read(secretPath)
	if err != nil {
		log.Fatalf("Échec de la lecture du secret Vault (%s): %v", secretPath, err)
	}
    
    // Vérifie si le secret ou ses données existent
	if secret == nil || secret.Data == nil {
		log.Fatalf("Secret Vault non trouvé ou vide à l'adresse: %s. Assurez-vous qu'il a été écrit.", secretPath)
	}

	// 3. Extraction de la valeur
	// Le chemin "secret/data/..." renvoie les données sous "data" -> "data"
	data, ok := secret.Data["data"].(map[string]interface{})
	if !ok {
		log.Fatalf("Structure de données Vault inattendue à: %s", secretPath)
	}

	key, ok := data["token_key"].(string) // Assurez-vous que 'token_key' est bien la clé utilisée lors de l'écriture
	if !ok || key == "" {
		log.Fatal("Clé 'token_key' introuvable dans le secret Vault")
	}

	// 4. Attribution de la clé globale
	JWTSecretKey = []byte(key)
	log.Println("Clé JWT récupérée avec succès depuis HashiCorp Vault.")
}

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
	// 1. Initialiser le Vault et charger la clé secrète
	initVault()

    // Initialiser la BDD avant de démarrer le serveur
    initDB()

    r := gin.Default()

    // Swagger
    r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

    // Login public -> Passe l'objet DB au lieu du slice users
    r.POST("/api/v1/login", func(c *gin.Context) { handlers.Login(c, DB, JWTSecretKey) })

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