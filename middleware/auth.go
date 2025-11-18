package middleware

import (
    "fmt"
    "strings"

    "github.com/gin-gonic/gin"
    jwt "github.com/golang-jwt/jwt/v5"
)

// AuthMiddlewareJWT vérifie le JWT.
// Il prend la clé secrète de signature en argument (qui sera chargée du Vault dans main.go).
func AuthMiddlewareJWT(jwtSigningKey []byte) gin.HandlerFunc { // <-- Modification de la signature
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
            c.JSON(401, gin.H{"error": "Missing or invalid token"})
            c.Abort()
            return
        }
        tokenString := strings.TrimPrefix(authHeader, "Bearer ")

        // Le token utilise maintenant la clé passée en argument
        token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
            if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
                return nil, fmt.Errorf("Unexpected signing method")
            }
            return jwtSigningKey, nil // <-- Utilisation de la clé fournie
        })

        if err != nil || !token.Valid {
            c.JSON(401, gin.H{"error": "Invalid token"})
            c.Abort()
            return
        }

        claims := token.Claims.(jwt.MapClaims)
        c.Set("username", claims["username"])
        c.Set("role", claims["role"])
        c.Next()
    }
}

// RoleMiddleware n'a pas besoin d'être modifié
func RoleMiddleware(requiredRole string) gin.HandlerFunc {
    return func(c *gin.Context) {
        roleValue, exists := c.Get("role")
        if !exists {
            c.JSON(403, gin.H{"error": "Forbidden"})
            c.Abort()
            return
        }

        role, ok := roleValue.(string)
        if !ok || role != requiredRole {
            c.JSON(403, gin.H{"error": "Forbidden"})
            c.Abort()
            return
        }

        c.Next()
    }
}