// Package middleware : vérification du JWT émis par l'API MyEdisac (etlEdisac).
// Même secret que etlEdisac (JWT_SECRET), algorithme HS256, expiration contrôlée.
package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// verifierJWT renvoie le username du jeton, ou ok=false si le jeton est invalide ou expiré.
func verifierJWT(jeton string, secret []byte) (string, bool) {
	parties := strings.Split(jeton, ".")
	if len(parties) != 3 {
		return "", false
	}

	// En-tête : seul HS256 est accepté (pas de « none » ni d'autre algorithme)
	brutEntete, err := base64.RawURLEncoding.DecodeString(parties[0])
	if err != nil {
		return "", false
	}
	var entete struct {
		Alg string `json:"alg"`
	}
	if json.Unmarshal(brutEntete, &entete) != nil || entete.Alg != "HS256" {
		return "", false
	}

	// Signature
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(parties[0] + "." + parties[1]))
	attendue := mac.Sum(nil)
	recue, err := base64.RawURLEncoding.DecodeString(parties[2])
	if err != nil || !hmac.Equal(attendue, recue) {
		return "", false
	}

	// Contenu : expiration obligatoire
	brutContenu, err := base64.RawURLEncoding.DecodeString(parties[1])
	if err != nil {
		return "", false
	}
	var contenu struct {
		Username string  `json:"username"`
		Exp      float64 `json:"exp"`
	}
	if json.Unmarshal(brutContenu, &contenu) != nil || contenu.Exp == 0 {
		return "", false
	}
	if time.Now().Unix() >= int64(contenu.Exp) {
		return "", false
	}
	return contenu.Username, true
}

// ExigerJWT refuse toute requête sans « Authorization: Bearer <jwt> » valide.
func ExigerJWT(secret string) gin.HandlerFunc {
	cle := []byte(secret)
	return func(c *gin.Context) {
		entete := c.GetHeader("Authorization")
		if !strings.HasPrefix(entete, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"statut": "ko", "message": "Unauthorized"})
			return
		}
		username, ok := verifierJWT(strings.TrimPrefix(entete, "Bearer "), cle)
		if !ok {
			// 401 (et non 403) : jeton faux ou expiré = session invalide, le front déconnecte
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"statut": "ko", "message": "Unauthorized"})
			return
		}
		c.Set("username", username)
		c.Next()
	}
}
