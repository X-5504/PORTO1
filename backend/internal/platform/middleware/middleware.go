// Overtake — Speed Tracker & Trip Ranking App
// SPDX-License-Identifier: UNLICENSED

package middleware

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"overtake/backend/internal/model"
)

type contextKey string

const (
	authUserKey  contextKey = "auth_user"
	validatedKey contextKey = "validated_body"
)

type AuthUser struct {
	UserID string     `json:"sub"`
	Tier   model.Tier `json:"tier"`
	Exp    int64      `json:"exp"`
}

type Validatable interface {
	Validate() error
}

func Recover(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if recovered := recover(); recovered != nil {
					if log != nil {
						log.Error("panic recovered", slog.Any("panic", recovered), slog.String("stack", string(debug.Stack())))
					}
					writeError(w, http.StatusInternalServerError, "internal_error", "internal server error")
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

func RequestLog(log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)
			if log != nil {
				log.Info("http request",
					slog.String("method", r.Method),
					slog.String("path", r.URL.Path),
					slog.Int("status", rec.status),
					slog.Duration("duration", time.Since(start)),
					slog.String("remote_addr", r.RemoteAddr),
				)
			}
		})
	}
}

func Auth(secret string, log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, err := verifyBearer(r.Header.Get("Authorization"), secret)
			if err != nil {
				if log != nil {
					log.Warn("auth rejected", slog.String("reason", err.Error()))
				}
				writeError(w, http.StatusUnauthorized, "unauthorized", "valid bearer token required")
				return
			}
			ctx := context.WithValue(r.Context(), authUserKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func Validate[T Validatable](log *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer r.Body.Close()

			var payload T
			decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(&payload); err != nil {
				if log != nil {
					log.Warn("invalid json body", slog.String("error", err.Error()))
				}
				writeError(w, http.StatusUnprocessableEntity, "invalid_json", "request body must be valid JSON")
				return
			}
			if err := payload.Validate(); err != nil {
				writeError(w, http.StatusUnprocessableEntity, "validation_failed", err.Error())
				return
			}

			ctx := context.WithValue(r.Context(), validatedKey, payload)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func CurrentUser(ctx context.Context) (AuthUser, bool) {
	user, ok := ctx.Value(authUserKey).(AuthUser)
	return user, ok
}

func Validated[T any](r *http.Request) (T, bool) {
	payload, ok := r.Context().Value(validatedKey).(T)
	return payload, ok
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func verifyBearer(header string, secret string) (AuthUser, error) {
	if secret == "" {
		return AuthUser{}, errors.New("auth secret is not configured")
	}
	if !strings.HasPrefix(header, "Bearer ") {
		return AuthUser{}, errors.New("missing bearer prefix")
	}

	token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return AuthUser{}, errors.New("token must contain payload and signature")
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return AuthUser{}, errors.New("invalid token payload encoding")
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return AuthUser{}, errors.New("invalid token signature encoding")
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(parts[0]))
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return AuthUser{}, errors.New("invalid token signature")
	}

	var claims AuthUser
	if err := json.Unmarshal(payload, &claims); err != nil {
		return AuthUser{}, errors.New("invalid token claims")
	}
	if claims.UserID == "" {
		return AuthUser{}, errors.New("missing subject claim")
	}
	if claims.Tier != "" && !claims.Tier.Valid() {
		return AuthUser{}, errors.New("invalid tier claim")
	}
	if claims.Exp > 0 && time.Now().Unix() >= claims.Exp {
		return AuthUser{}, errors.New("expired token")
	}
	return claims, nil
}

func writeError(w http.ResponseWriter, status int, code string, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]map[string]string{
		"error": {"code": code, "message": message},
	})
}
