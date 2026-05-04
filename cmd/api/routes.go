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
	v1.POST("/callback/duitku/topup", app.callbackDuitkuTopUpHandler)
	v1.POST("/callback/duitku/order", app.callbackDuitkuOrderHandler)
	v1.POST("/callback/digiflazz/:invoice", app.callbackDigiflazzHandler)

	/* ------------------------- Asset routes ------------------------- */
	common := v1.Group("")
	common.POST("/assets/images", app.commonUploadImageHandler)
	common.DELETE("/assets/images", app.commonDeleteImageHandler)

	/* ---------------------- Front Public Routes --------------------- */
	frontPublic := v1.Group("")

	// Auth Routes
	frontPublic.POST("/signup", app.frontSignUpHandler)
	frontPublic.POST("/signin", app.frontSignInHandler)
	frontPublic.POST("/activate-account", app.frontActivateAccountHandler)
	frontPublic.POST("/request-otp", app.frontRequestOTPHandler)
	frontPublic.POST("/request-password", app.frontRequestPasswordHandler)
	frontPublic.POST("/reset-password", app.frontResetPasswordHandler)

	// Games Routes
	frontPublic.GET("/games", app.commonGetManyGamesHandler)
	frontPublic.GET("/games/:id", app.commonGetOneGameHandler)

	// Game Categories Routes
	frontPublic.GET("/game-categories", app.commonGetManyGameCategoriesHandler)
	frontPublic.GET("/game-categories/:id", app.commonGetOneGameCategoryHandler)

	// Game Genres Routes
	frontPublic.GET("/game-genres", app.commonGetManyGameGenresHandler)
	frontPublic.GET("/game-genres/:id", app.commonGetOneGameGenreHandler)

	// Product Categories Routes
	frontPublic.GET("/product-categories", app.commonGetManyProductCategoriesHandler)
	frontPublic.GET("/product-categories/:id", app.commonGetOneProductCategoryHandler)

	// Product Providers Routes
	frontPublic.GET("/product-providers", app.commonGetManyProductProvidersHandler)
	frontPublic.GET("/product-providers/:id", app.commonGetOneProductProviderHandler)

	// Products Routes
	frontPublic.GET("/products", app.commonGetManyProductsHandler)
	frontPublic.GET("/products/:id", app.commonGetOneProductHandler)

	// Payment Methods Routes
	frontPublic.GET("/payment-methods", app.commonGetManyPaymentMethodsHandler)
	frontPublic.GET("/payment-methods/:id", app.commonGetOnePaymentMethodHandler)

	// Orders Routes
	frontPublic.POST("/orders", app.frontCreateOrderHandler)
	frontPublic.GET("/orders/:invoice", app.frontGetOneInvoiceOrderHandler)

	/* --------------------- Front Private Routes --------------------- */
	frontPrivate := v1.Group("")
	frontPrivate.Use(app.withRequeireAuthentication(), app.withRequireVerifiedUser())

	// Auth routes
	frontPrivate.POST("/signout", app.signOutHandler)

	// Users routes
	frontPrivate.GET("/users/me", app.frontGetOneOwnProfileHandler)
	frontPrivate.PATCH("/user/:id", app.frontPatchUserHandler)

	// Topups routes
	frontPrivate.POST("/topups", app.frontCreateTopupHandler)
	frontPrivate.GET("/topups", app.frontGetAllOwnTopupsHandler)
	frontPrivate.GET("/topups/:id", app.frontGetOneOwnIdTopupHandler)

	// Orders routes
	frontPrivate.GET("/orders", app.frontGetAllOwnOrderHandler)
	frontPrivate.GET("/orders/:id", app.frontGetOneOwnIdOrderHandler)

	/* -------------------- Dashboard Public Routes ------------------- */
	dashboardPublic := v1.Group("/dashboard")

	// Auth routes
	dashboardPublic.POST("/signin", app.dashboardSignInHandler)

	/* ------------------- Dashboard Private Routes ------------------- */
	dashboardPrivate := v1.Group("/dashboard")
	dashboardPrivate.Use(app.withRequeireAuthentication(), app.withRequireVerifiedUser())

	// Auth Routes
	dashboardPrivate.POST("/signout", app.signOutHandler)
	dashboardPrivate.GET("/statistik", app.dashboardGetStatistikHandler)

	// Roles Routes
	dashboardPrivate.GET("/roles", app.dashboardGetManyRolesHandler)
	dashboardPrivate.GET("/roles/:id", app.dashboardGetOneRoleHandler)
	dashboardPrivate.POST("/roles", app.dashboardCreateRoleHandler)
	dashboardPrivate.PATCH("/roles/:id", app.dashboardPatchRoleHandler)
	dashboardPrivate.PATCH("/roles/:id/restore", app.dashboardRestoreRoleHandler)
	dashboardPrivate.DELETE("/roles/:id", app.dashboardDeleteRoleHandler)

	// Permissions routes
	dashboardPrivate.GET("/permissions", app.dashboardGetManyPermissionsHandler)
	dashboardPrivate.GET("/permissions/:id", app.dashboardGetOnePermissionHandler)

	// Users routes
	dashboardPrivate.GET("/users", app.dashboardGetManyUsersHandler)
	dashboardPrivate.GET("/users/:id", app.commonGetOneUserHandler)
	dashboardPrivate.POST("/users", app.dashboardCreateUserHandler)
	dashboardPrivate.PATCH("/users/:id", app.dashboardPatchUserHandler)
	dashboardPrivate.PATCH("/users/:id/restore", app.dashboardRestoreUserHandler)
	dashboardPrivate.DELETE("/users/:id", app.dashboardDeleteUserHandler)
	dashboardPrivate.GET("/users/me", app.frontGetOneOwnProfileHandler)

	// Games routes
	dashboardPrivate.GET("/games", app.commonGetManyGamesHandler)
	dashboardPrivate.GET("/games/:id", app.commonGetOneGameHandler)
	dashboardPrivate.POST("/games", app.dashboardCreateGameHandler)
	dashboardPrivate.PATCH("/games/:id", app.dashboardPatchGameHandler)
	dashboardPrivate.DELETE("/games/:id", app.dashboardDeleteGameHandler)
	dashboardPrivate.PATCH("/games/:id/restore", app.dashboardRestoreGameHandler)

	// Game Categories routes
	dashboardPrivate.GET("/game-categories", app.commonGetManyGameCategoriesHandler)
	dashboardPrivate.GET("/game-categories/:id", app.commonGetOneGameCategoryHandler)
	dashboardPrivate.POST("/game-categories", app.dashboardCreateGameCategoryHandler)
	dashboardPrivate.PATCH("/game-categories/:id", app.dashboardPatchGameCategoryHandler)
	dashboardPrivate.DELETE("/game-categories/:id", app.dashboardDeleteGameCategoryHandler)
	dashboardPrivate.PATCH("/game-categories/:id/restore", app.dashboardRestoreGameCategoryHandler)

	// Game Genres routes
	dashboardPrivate.GET("/game-genres", app.commonGetManyGameGenresHandler)
	dashboardPrivate.GET("/game-genres/:id", app.commonGetOneGameGenreHandler)
	dashboardPrivate.POST("/game-genres", app.dashboardCreateGameGenreHandler)
	dashboardPrivate.PATCH("/game-genres/:id", app.dashboardPatchGameGenreHandler)
	dashboardPrivate.DELETE("/game-genres/:id", app.dashboardDeleteGameGenreHandler)
	dashboardPrivate.PATCH("/game-genres/:id/restore", app.dashboardRestoreGameGenreHandler)

	// Product Categories routes
	dashboardPrivate.GET("/product-categories", app.commonGetManyProductCategoriesHandler)
	dashboardPrivate.GET("/product-categories/:id", app.commonGetOneProductCategoryHandler)
	dashboardPrivate.POST("/product-categories", app.dashboardCreateProductCategoryHandler)
	dashboardPrivate.PATCH("/product-categories/:id", app.dashboardPatchProductCategoryHandler)
	dashboardPrivate.DELETE("/product-categories/:id", app.dashboardDeleteProductCategoryHandler)
	dashboardPrivate.PATCH("/product-categories/:id/restore", app.dashboardRestoreProductCategoryHandler)

	// Product Providers routes
	dashboardPrivate.GET("/product-providers", app.commonGetManyProductProvidersHandler)
	dashboardPrivate.GET("/product-providers/:id", app.commonGetOneProductProviderHandler)
	dashboardPrivate.POST("/product-providers", app.dashboardCreateProductProviderHandler)
	dashboardPrivate.PATCH("/product-providers/:id", app.dashboardPatchProductProviderHandler)
	dashboardPrivate.DELETE("/product-providers/:id", app.dashboardDeleteProductProviderHandler)
	dashboardPrivate.PATCH("/product-providers/:id/restore", app.dashboardRestoreProductProviderHandler)

	// Products routes
	dashboardPrivate.GET("/products", app.commonGetManyProductsHandler)
	dashboardPrivate.GET("/products/:id", app.commonGetOneProductHandler)
	dashboardPrivate.POST("/products", app.dashboardCreateProductHandler)
	dashboardPrivate.PATCH("/products/:id", app.dashboardPatchProductHandler)
	dashboardPrivate.DELETE("/products/:id", app.dashboardDeleteProductHandler)
	dashboardPrivate.PATCH("/products/:id/restore", app.dashboardRestoreProductHandler)

	// Payment Methods routes
	dashboardPrivate.GET("/payment-methods", app.commonGetManyPaymentMethodsHandler)
	dashboardPrivate.GET("/payment-methods/:id", app.commonGetOnePaymentMethodHandler)
	dashboardPrivate.POST("/payment-methods", app.dashboardCreatePaymentMethodHandler)
	dashboardPrivate.PATCH("/payment-methods/:id", app.dashboardPatchPaymentMethodHandler)
	dashboardPrivate.DELETE("/payment-methods/:id", app.dashboardDeletePaymentMethodHandler)
	dashboardPrivate.PATCH("/payment-methods/:id/restore", app.dashboardRestorePaymentMethodHandler)

	// Payment Method Categories routes
	dashboardPrivate.GET("/payment-method-categories", app.commonGetManyPaymentMethodCategoriesHandler)
	dashboardPrivate.GET("/payment-method-categories/:id", app.commonGetOnePaymentMethodCategoryHandler)
	dashboardPrivate.POST("/payment-method-categories", app.dashboardCreatePaymentMethodCategoryHandler)
	dashboardPrivate.PATCH("/payment-method-categories/:id", app.dashboardPatchPaymentMethodCategoryHandler)
	dashboardPrivate.DELETE("/payment-method-categories/:id", app.dashboardDeletePaymentMethodCategoryHandler)
	dashboardPrivate.PATCH("/payment-method-categories/:id/restore", app.dashboardRestorePaymentMethodCategoryHandler)

	// Banners routes
	dashboardPrivate.GET("/banners", app.commonGetManyBannersHandler)
	dashboardPrivate.GET("/banners/:id", app.commonGetOneBannerHandler)
	dashboardPrivate.POST("/banners", app.dashboardCreateBannerHandler)
	dashboardPrivate.PATCH("/banners/:id", app.dashboardPatchBannerHandler)
	dashboardPrivate.DELETE("/banners/:id", app.dashboardDeleteBannerHandler)
	dashboardPrivate.PATCH("/banners/:id/restore", app.dashboardRestoreBannerHandler)

	// FAQs routes
	dashboardPrivate.GET("/faqs", app.commonGetManyFaqsHandler)
	dashboardPrivate.GET("/faqs/:id", app.commonGetOneFaqHandler)
	dashboardPrivate.POST("/faqs", app.dashboardCreateFaqHandler)
	dashboardPrivate.PATCH("/faqs/:id", app.dashboardPatchFaqHandler)
	dashboardPrivate.PATCH("/faqs/:id/restore", app.dashboardRestoreFaqHandler)
	dashboardPrivate.DELETE("/faqs/:id", app.dashboardDeleteFaqHandler)
	dashboardPrivate.GET("/faq-categories", app.commonGetManyFaqCategoriesHandler)
	dashboardPrivate.GET("/faq-categories/:id", app.commonGetOneFaqCategoryHandler)
	dashboardPrivate.POST("/faq-categories", app.dashboardCreateFaqCategoryHandler)
	dashboardPrivate.PATCH("/faq-categories/:id", app.dashboardPatchFaqCategoryHandler)
	dashboardPrivate.PATCH("/faq-categories/:id/restore", app.dashboardRestoreFaqCategoryHandler)
	dashboardPrivate.DELETE("/faq-categories/:id", app.dashboardDeleteFaqCategoryHandler)

	// Legal document routes
	dashboardPrivate.GET("/policies/:slug", app.commonGetLegalDocumentHandler)
	dashboardPrivate.PATCH("/policies/:slug", app.dashboardUpsertLegalDocumentHandler)

	// Topups routes
	dashboardPrivate.GET("/topups", app.dashboardGetAllTopupsHandler)
	dashboardPrivate.GET("/topups/:id", app.dashboardGetOneIdTopupHandler)
	dashboardPrivate.PATCH("/topups/:id", app.dashboardPatchTopupHandler)
	dashboardPrivate.PATCH("/topups/:id/restore", app.dashboardRestoreTopupHandler)
	dashboardPrivate.DELETE("/topups/:id", app.dashboardDeleteTopupHandler)

	// Orders routes
	dashboardPrivate.GET("/orders", app.dashboardGetAllOrdersHandler)
	dashboardPrivate.GET("/orders/:id", app.dashboardGetOneIdOrderHandler)
	dashboardPrivate.PATCH("/orders/:id", app.dashboardPatchOrderHandler)
	dashboardPrivate.PATCH("/orders/:id/restore", app.dashboardRestoreOrderHandler)
	dashboardPrivate.DELETE("/orders/:id", app.dashboardDeleteOrderHandler)

	// FAQ routes
	frontPublic.GET("/faqs", app.commonGetManyFaqsHandler)
	frontPublic.GET("/faqs/:id", app.commonGetOneFaqHandler)
	frontPublic.GET("/faq-categories", app.commonGetManyFaqCategoriesHandler)
	frontPublic.GET("/faq-categories/:id", app.commonGetOneFaqCategoryHandler)

	// Legal document routes
	frontPublic.GET("/policies/:slug", app.commonGetLegalDocumentHandler)

	return ec
}
