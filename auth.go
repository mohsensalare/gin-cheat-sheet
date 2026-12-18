package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	accessLifetime  = 30 * time.Minute // ACCESS_TOKEN_LIFETIME
	refreshLifetime = 24 * time.Hour   // REFRESH_TOKEN_LIFETIME
)

// ---- Users ----

// createUser is User.objects.create_user(): it never stores the raw password.
func createUser(db *gorm.DB, username, password string) (User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, err
	}
	user := User{Username: username, PasswordHash: string(hash)}
	return user, db.Create(&user).Error
}

type LoginInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// login is authenticate(username=..., password=...). On failure it has written the response.
func login(c *gin.Context, db *gorm.DB) (User, bool) {
	var in LoginInput
	if !bind(c, &in) {
		return User{}, false
	}
	var user User
	err := db.Where("username = ?", in.Username).First(&user).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		fail(c, err)
		return User{}, false
	}
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "No active account found with the given credentials"})
		return User{}, false
	}
	return user, true
}

// ---- Token authentication ----

// obtainToken is obtain_auth_token: Token.objects.get_or_create(user=user).
func obtainToken(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := login(c, db)
		if !ok {
			return
		}
		key := make([]byte, 20)
		rand.Read(key) // crypto/rand, never math/rand
		token := Token{UserID: user.ID}
		err := db.Where(Token{UserID: user.ID}).
			Attrs(Token{Key: hex.EncodeToString(key)}).
			FirstOrCreate(&token).Error
		if err != nil {
			fail(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"token": token.Key})
	}
}

// Authenticator is an authentication class: who is this request from?
type Authenticator func(c *gin.Context) (userID uint, ok bool)

// TokenAuth reads "Authorization: Token <key>" and looks the key up in the database.
func TokenAuth(db *gorm.DB) Authenticator {
	return func(c *gin.Context) (uint, bool) {
		key, found := strings.CutPrefix(c.GetHeader("Authorization"), "Token ")
		if !found {
			return 0, false
		}
		var token Token
		if err := db.Where("key = ?", key).First(&token).Error; err != nil {
			return 0, false
		}
		return token.UserID, true
	}
}

// ---- JWT authentication ----

// Claims is the JWT payload. Type stops a refresh token being used as an access token.
type Claims struct {
	Type string `json:"token_type"`
	jwt.RegisteredClaims
}

func newJWT(secret []byte, userID uint, kind string, lifetime time.Duration) (string, error) {
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		Type: kind,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(uint64(userID), 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(lifetime)),
		},
	}).SignedString(secret)
}

func parseJWT(secret []byte, raw, kind string) (uint, error) {
	var claims Claims
	_, err := jwt.ParseWithClaims(raw, &claims,
		func(*jwt.Token) (any, error) { return secret, nil },
		jwt.WithValidMethods([]string{"HS256"}), // never trust the token's own "alg"
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return 0, err
	}
	if claims.Type != kind {
		return 0, errors.New("wrong token type")
	}
	id, err := strconv.ParseUint(claims.Subject, 10, 63)
	return uint(id), err
}

// JWTAuth reads "Authorization: Bearer <token>". No database query is needed.
func JWTAuth(secret []byte) Authenticator {
	return func(c *gin.Context) (uint, bool) {
		raw, found := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !found {
			return 0, false
		}
		id, err := parseJWT(secret, raw, "access")
		return id, err == nil
	}
}

// obtainPair is TokenObtainPairView.
func obtainPair(db *gorm.DB, secret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := login(c, db)
		if !ok {
			return
		}
		access, err := newJWT(secret, user.ID, "access", accessLifetime)
		if err != nil {
			fail(c, err)
			return
		}
		refresh, err := newJWT(secret, user.ID, "refresh", refreshLifetime)
		if err != nil {
			fail(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"access": access, "refresh": refresh})
	}
}

type RefreshInput struct {
	Refresh string `json:"refresh" binding:"required"`
}

// refreshAccess is TokenRefreshView.
func refreshAccess(secret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in RefreshInput
		if !bind(c, &in) {
			return
		}
		userID, err := parseJWT(secret, in.Refresh, "refresh")
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"detail": "Token is invalid or expired"})
			return
		}
		access, err := newJWT(secret, userID, "access", accessLifetime)
		if err != nil {
			fail(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"access": access})
	}
}

// ---- Permission ----

// IsAuthenticatedOrReadOnly tries each authenticator in order; the first match wins.
func IsAuthenticatedOrReadOnly(auths ...Authenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, auth := range auths {
			if id, ok := auth(c); ok {
				c.Set("userID", id) // request.user; read it with c.GetUint("userID")
				c.Next()
				return
			}
		}
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions: // SAFE_METHODS
			c.Next()
		default:
			c.AbortWithStatusJSON(http.StatusUnauthorized,
				gin.H{"detail": "Authentication credentials were not provided."})
		}
	}
}
