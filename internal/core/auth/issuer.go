package core_auth_jwt

import (
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWT = Header.Payload.Signature

type Issuer struct {
	secret []byte
	ttl    time.Duration
}

func NewIssuer(secret string, ttl time.Duration) (*Issuer, error) {
	if len(secret) < 32 {
		return nil, errors.New("JWT secret must be at least 32 bytes")
	}

	if ttl <= 0 {
		return nil, errors.New("JWT TTL must be positive")
	}

	return &Issuer{
		secret: []byte(secret),
		ttl:    ttl,
	}, nil
}

func (i *Issuer) GenerateAccessToken(userID int64) (string, error) {
	claims := jwt.RegisteredClaims{ // формируем содержимое Payload
		Subject: strconv.FormatInt(userID, 10),
	}

	now := time.Now()
	claims.IssuedAt = jwt.NewNumericDate(now)
	claims.ExpiresAt = jwt.NewNumericDate(now.Add(i.ttl))

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	accessToken, err := token.SignedString(i.secret)
	if err != nil {
		return "", err
	}
	return accessToken, nil
}

func (i *Issuer) ValidateAccessToken(accessToken string) (int64, error) {
	claims := jwt.RegisteredClaims{}
	keyFunc := func(token *jwt.Token) (any, error) {
		return i.secret, nil
	}

	token, err := jwt.ParseWithClaims(
		accessToken,
		&claims, // куда записываются данные Payload
		keyFunc, // как достать секретный ключ
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithExpirationRequired(), // поле ExpiresAt, если токен просрочен или поле exp отсутствует, то ошибка
	)
	if err != nil {
		return 0, err
	}
	if !token.Valid { // после этого JWT-token считается проверенным
		return 0, errors.New("invalid access token")
	}

	userID, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil {
		return 0, err
	}
	if userID <= 0 {
		return 0, errors.New("Id bellow zero")
	}

	return userID, nil
}
