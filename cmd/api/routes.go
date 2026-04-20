package main

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/internal/serializer"
	"github.com/ucok-man/bocilmayo-backend/internal/validator"
)

func (app *application) routes() http.Handler {
	ec := echo.New()
	ec.JSONSerializer = serializer.New()
	ec.Validator = validator.New()
	ec.HTTPErrorHandler = app.HTTPErrorHandler

	ec.RouteNotFound("/*", func(c *echo.Context) error {
		return app.ErrNotFoundResource()
	})

	ec.Use(app.withRecover())
	ec.Use(app.withCORS())
	ec.Use(app.withRequestLogger())
	ec.Use(app.withCheckAuthentication())

	v1 := ec.Group("/api/v1")

	// Swagger Routes
	v1.FileFS("/swagger.yaml", "docs/swagger.yaml", swaggerFile)
	v1.GET("/docs", app.serveSwaggerUI)

	// Health Routes
	v1.GET("/healthcheck", app.healthcheckHandler)
	v1.POST("/callback/duitku", app.callbackDuitkuHandler)
	v1.POST("/callback/digiflazz/:invoice", app.callbackDigiflazzHandler)

	{
		// Common routes
		common := v1.Group("")
		common.POST("/assets/images", app.commonUploadImageHandler)
		common.DELETE("/assets/images", app.commonDeleteImageHandler)
	}

	{
		// front public routes
		frontPublic := v1.Group("")
		{
			// Auth routes
			frontPublic.POST("/signup", app.frontSignUpHandler)
			frontPublic.POST("/signin", app.frontSignInHandler)
			frontPublic.POST("/activate-account", app.frontActivateAccountHandler)
			frontPublic.POST("/request-otp", app.frontRequestOTPHandler)
			frontPublic.POST("/request-password", app.frontRequestPasswordHandler)
			frontPublic.POST("/reset-password", app.frontResetPasswordHandler)
		}

		{
			// orders routes
			frontPublic.POST("/orders", app.frontCreateOrderHandler)
		}

		// front protected routes
		frontPrivate := v1.Group("")
		frontPrivate.Use(app.withRequeireAuthentication())

		{
			// Auth routes
			frontPrivate.POST("/signout", app.signOutHandler)
		}

		{
			// Users routes
			frontPrivate.PATCH("/user/:id", app.frontPatchUserHandler)
		}

		{
			// Games routes
			frontPrivate.GET("/games", app.commonGetManyGamesHandler)
			frontPrivate.GET("/games/:id", app.commonGetOneGameHandler)
		}
	}

	{
		// dashboard public routes
		dashboardPublic := v1.Group("/dashboard")
		{
			// Auth routes
			dashboardPublic.POST("/signin", app.dashboardSignInHandler)
		}

		// dashboard protected routes
		dashboardPrivate := v1.Group("/dashboard")
		dashboardPrivate.Use(app.withRequeireAuthentication(), app.withRequireVerifiedUser())
		{
			// Auth routes
			dashboardPrivate.POST("/signout", app.signOutHandler)
		}

		{
			// roles routes
			dashboardPrivate.GET("/roles", app.dashboardGetManyRolesHandler)
			dashboardPrivate.GET("/roles/:id", app.dashboardGetOneRoleHandler)
			dashboardPrivate.POST("/roles", app.dashboardCreateRoleHandler)
			dashboardPrivate.PATCH("/roles/:id", app.dashboardPatchRoleHandler)
			dashboardPrivate.DELETE("/roles/:id", app.dashboardDeleteRoleHandler)
		}

		{
			// permissions routes
			dashboardPrivate.GET("/permissions", app.dashboardGetManyPermissionsHandler)
			dashboardPrivate.GET("/permissions/:id", app.dashboardGetOnePermissionHandler)
		}

		{
			// Users routes
			dashboardPrivate.GET("/users", app.dashboardGetManyUsersHandler)
			dashboardPrivate.GET("/users/:id", app.commonGetOneUserHandler)
			dashboardPrivate.POST("/users", app.dashboardCreateUserHandler)
			dashboardPrivate.PATCH("/users/:id", app.dashboardPatchUserHandler)
			dashboardPrivate.DELETE("/users/:id", app.dashboardDeleteUserHandler)
		}

		{
			// Games routes
			dashboardPrivate.GET("/games", app.commonGetManyGamesHandler)
			dashboardPrivate.GET("/games/:id", app.commonGetOneGameHandler)
			dashboardPrivate.POST("/games", app.dashboardCreateGameHandler)
			dashboardPrivate.PATCH("/games/:id", app.dashboardPatchGameHandler)
			dashboardPrivate.DELETE("/games/:id", app.dashboardDeleteGameHandler)
		}

		{
			// Game Categories routes
			dashboardPrivate.GET("/game-categories", app.commonGetManyGameCategoriesHandler)
			dashboardPrivate.GET("/game-categories/:id", app.commonGetOneGameCategoryHandler)
			dashboardPrivate.POST("/game-categories", app.dashboardCreateGameCategoryHandler)
			dashboardPrivate.PATCH("/game-categories/:id", app.dashboardPatchGameCategoryHandler)
			dashboardPrivate.DELETE("/game-categories/:id", app.dashboardDeleteGameCategoryHandler)
		}

		{
			// Game Genres routes
			dashboardPrivate.GET("/game-genres", app.commonGetManyGameGenresHandler)
			dashboardPrivate.GET("/game-genres/:id", app.commonGetOneGameGenreHandler)
			dashboardPrivate.POST("/game-genres", app.dashboardCreateGameGenreHandler)
			dashboardPrivate.PATCH("/game-genres/:id", app.dashboardPatchGameGenreHandler)
			dashboardPrivate.DELETE("/game-genres/:id", app.dashboardDeleteGameGenreHandler)
		}

		{
			// Product Categories routes
			dashboardPrivate.GET("/product-categories", app.commonGetManyProductCategoriesHandler)
			dashboardPrivate.GET("/product-categories/:id", app.commonGetOneProductCategoryHandler)
			dashboardPrivate.POST("/product-categories", app.dashboardCreateProductCategoryHandler)
			dashboardPrivate.PATCH("/product-categories/:id", app.dashboardPatchProductCategoryHandler)
			dashboardPrivate.DELETE("/product-categories/:id", app.dashboardDeleteProductCategoryHandler)
		}

		{
			// Product Providers routes
			dashboardPrivate.GET("/product-providers", app.commonGetManyProductProvidersHandler)
			dashboardPrivate.GET("/product-providers/:id", app.commonGetOneProductProviderHandler)
			dashboardPrivate.POST("/product-providers", app.dashboardCreateProductProviderHandler)
			dashboardPrivate.PATCH("/product-providers/:id", app.dashboardPatchProductProviderHandler)
			dashboardPrivate.DELETE("/product-providers/:id", app.dashboardDeleteProductProviderHandler)
		}

		{
			// Products routes
			dashboardPrivate.GET("/products", app.commonGetManyProductsHandler)
			dashboardPrivate.GET("/products/:id", app.commonGetOneProductHandler)
			dashboardPrivate.POST("/products", app.dashboardCreateProductHandler)
			dashboardPrivate.PATCH("/products/:id", app.dashboardPatchProductHandler)
			dashboardPrivate.DELETE("/products/:id", app.dashboardDeleteProductHandler)
		}
	}

	return ec
}
