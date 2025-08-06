package token

import (
	"context"
	"fmt"
	"school/errors"
	"school/models"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc/metadata"
)

const (
	jwtPrefix = "Bearer "
	mdUserID  = "md-user-id"
	mdToken   = "md-token"
)

type jwtToken struct{}

type Token struct {
	UserID int64 `json:"user_id"`
	jwt.RegisteredClaims

	token string
}

// GenerateToken token
func GenerateToken(jwtSecret string, user models.User) (string, error) {
	claims := &Token{
		UserID: user.ID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(7 * 24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	str, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		return "", err
	}
	return jwtPrefix + str, nil
}

// ParseToken token
func ParseToken(jwtSecret string, tokenString string) (*Token, error) {
	token, err := jwt.ParseWithClaims(
		trimBearerPrefixFromToken(tokenString),
		&Token{},
		func(t *jwt.Token) (any, error) {
			return []byte(jwtSecret), nil
		})
	if err != nil || !token.Valid {
		return nil, errors.NewCode(errors.ErrAuthVerify)
	}
	t, _ := token.Claims.(*Token)
	t.token = tokenString
	return t, nil
}

func trimBearerPrefixFromToken(token string) string {
	return strings.TrimPrefix(token, jwtPrefix)
}

func WithContext(ctx context.Context, token *Token) context.Context {
	ctx = context.WithValue(ctx, jwtToken{}, token)
	md := metadata.New(map[string]string{
		mdUserID: fmt.Sprintf("%v", token.UserID),
		mdToken:  token.token,
	})
	return metadata.NewOutgoingContext(ctx, md)
}

func GetTokenFromCtx(ctx context.Context) (*Token, error) {
	token := ctx.Value(jwtToken{})
	if token == nil {
		return nil, errors.NewCode(errors.ErrAuthVerify)
	}
	id, ok := token.(*Token)
	if !ok {
		return nil, errors.NewCode(errors.ErrAuthVerify)
	}
	return id, nil
}

func GetUserIDFromRpcCtx(ctx context.Context) (int64, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return 0, errors.NewCode(errors.ErrAuthVerify)
	}
	us := md.Get(mdUserID)
	if len(us) <= 0 {
		return 0, errors.NewCode(errors.ErrAuthVerify)
	}
	i, err := strconv.ParseInt(us[0], 10, 64)
	return i, err
}

func ParseRpcCtx(jwtSecret string, ctx context.Context) context.Context {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return ctx
	}

	tokenString := ""
	for k, v := range md {
		if k == mdToken {
			tokenString = v[0]
		}
		ctx = context.WithValue(ctx, k, v)
	}

	token, err := jwt.ParseWithClaims(
		trimBearerPrefixFromToken(tokenString),
		&Token{},
		func(t *jwt.Token) (any, error) {
			return []byte(jwtSecret), nil
		})
	if err != nil || !token.Valid {
		return ctx
	}
	t, _ := token.Claims.(*Token)
	t.token = tokenString
	return context.WithValue(ctx, jwtToken{}, t)
}
