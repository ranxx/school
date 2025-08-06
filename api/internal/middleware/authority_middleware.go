package middleware

import (
	"context"
	"net/http"
	"school/config"
	"school/constants"
	"school/errors"
	"school/pkg/db"
	"school/pkg/token"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type AuthorityMiddleware struct {
	rds  redis.UniversalClient
	pg   *gorm.DB
	auth config.Auth
}

func NewAuthorityMiddleware(rds redis.UniversalClient, pg *gorm.DB, auth config.Auth) *AuthorityMiddleware {
	return &AuthorityMiddleware{
		rds:  rds,
		pg:   pg,
		auth: auth,
	}
}

func (m *AuthorityMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tokenResult, err := m.rds.Get(r.Context(), constants.RedisUserToken+StripBearerPrefixFromToken(r.Header.Get("Authorization"))).Result()
		if err != nil && !errors.Is(err, redis.Nil) {
			logx.Errorw("get token from redis", logx.Field("error", err), logx.Field("detail", r.Header.Get("Authorization")))
			ServerErrorEncoder(r.Context(), w, err)
			return
		}

		if len(tokenResult) > 0 && strings.ToLower(tokenResult) == "black" {
			logx.Errorw("token in blacklist", logx.Field("detail", r.Header.Get("Authorization")))
			ServerErrorEncoder(r.Context(), w, errors.NewErrCode(errors.ErrPermissionDenied, "Token in blacklist"))
			return
		}

		tokenUser, err := token.ParseToken(m.auth.AccessSecret, r.Header.Get("Authorization"))
		if err != nil {
			logx.Errorw("token parse", logx.Field("error", err), logx.Field("detail", r.Header.Get("Authorization")))
			ServerErrorEncoder(r.Context(), w, errors.NewErrCode(errors.ErrTokenInvalid, "Invalid token"))
			return
		}
		ctx := token.WithContext(r.Context(), tokenUser)
		next(w, r.WithContext(ctx))
	}
}

// SetToken set
func SetToken(ctx context.Context, tokenStr string, seconds int64) error {
	return db.Redis().Set(ctx, constants.RedisUserToken+StripBearerPrefixFromToken(tokenStr), "", time.Duration(seconds)*time.Second).Err()
}

// StripBearerPrefixFromToken remove the bearer prefix in token string.
func StripBearerPrefixFromToken(token string) string {
	if len(token) > 6 && strings.ToUpper(token[0:7]) == "BEARER " {
		return token[7:]
	}

	return token
}
