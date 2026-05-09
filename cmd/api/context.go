package main

import (
	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

type contextKey string

const sessionContextKey = contextKey("session_user")

type SessionScope string

const (
	SessionScopeFront     SessionScope = "front"
	SessionScopeDashboard SessionScope = "dashboard"
	SessionScopeAll       SessionScope = "all"
	SessionScopeAnonymus  SessionScope = "anonymous"
)

type Session struct {
	User  *data.User   `json:"user"`
	Token *data.Token  `json:"token"`
	Scope SessionScope `json:"scope"`
}

func (app *application) contextSetSession(ctx *echo.Context, user *data.User, token *data.Token, scope SessionScope) {
	ctx.Set(string(sessionContextKey), &Session{
		User:  user,
		Token: token,
		Scope: scope,
	})
}

// The contextGetSession() retrieves the User struct from the request context.
func (app *application) contextGetSession(ctx *echo.Context) *Session {
	session, ok := ctx.Get(string(sessionContextKey)).(*Session)
	if !ok {
		panic("missing session value in request context")
	}
	return session
}
