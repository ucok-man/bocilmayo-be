package main

import (
	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

type contextKey string

const userContextKey = contextKey("user")

func (app *application) contextSetUser(ctx *echo.Context, user *data.User) {
	ctx.Set(string(userContextKey), user)
}

// The contextGetUser() retrieves the User struct from the request context.
func (app *application) contextGetUser(ctx *echo.Context) *data.User {
	user, ok := ctx.Get(string(userContextKey)).(*data.User)
	if !ok {
		panic("missing user value in request context")
	}
	return user
}
