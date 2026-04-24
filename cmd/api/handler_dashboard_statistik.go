package main

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

type dashboardStatistikQueryDTO struct {
	From            string `query:"from"`
	To              string `query:"to"`
	IsActive        *bool  `query:"is_active"`
	PaymentProvider string `query:"payment_provider" validate:"omitempty,oneof=manual duitku other"`
	OrderProvider   string `query:"order_provider" validate:"omitempty,max=255"`
	OrderStatus     string `query:"order_status" validate:"omitempty,oneof=pending processing success failed cancelled"`
	TopupStatus     string `query:"topup_status" validate:"omitempty,oneof=pending success cancelled"`
}

// dashboardGetStatistikHandler godoc
// @Summary     Dashboard statistics
// @Description Get aggregate dashboard statistics with optional filters
// @Tags        Dashboard
// @Produce     json
// @Security    BearerAuth
// @Success     200 {object} swaggerDashboardStatisticsResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /dashboard/statistik [get]
func (app *application) dashboardGetStatistikHandler(ctx *echo.Context) error {
	var input dashboardStatistikQueryDTO
	if err := ctx.Bind(&input); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&input); err != nil {
		return app.ErrFailedValidation(err)
	}

	startTime, err := parseDashboardStatistikBoundary(input.From, false)
	if err != nil {
		return app.ErrBadRequest(err.Error())
	}

	endTime, err := parseDashboardStatistikBoundary(input.To, true)
	if err != nil {
		return app.ErrBadRequest(err.Error())
	}

	users, _, err := app.models.Users.GetMany(data.QueryOptions{
		Filters:          []data.Filter{boolFilter("is_active", input.IsActive)},
		BypassPagination: true,
	})
	if err != nil {
		return app.ErrInternalServer(err, "[dashboardGetStatistikHandler] failed to get users", ctx.Request())
	}
	users = filterUsersByDate(users, startTime, endTime)

	roles, err := app.models.Roles.GetMany(data.QueryOptions{Filters: []data.Filter{boolFilter("is_active", input.IsActive)}, BypassPagination: true})
	if err != nil {
		return app.ErrInternalServer(err, "[dashboardGetStatistikHandler] failed to get roles", ctx.Request())
	}
	roles = filterRolesByDate(roles, startTime, endTime)

	gameCategories, err := app.models.GameCategories.GetMany(data.QueryOptions{Filters: []data.Filter{boolFilter("is_active", input.IsActive)}, BypassPagination: true})
	if err != nil {
		return app.ErrInternalServer(err, "[dashboardGetStatistikHandler] failed to get game categories", ctx.Request())
	}
	gameCategories = filterGameCategoriesByDate(gameCategories, startTime, endTime)

	gameGenres, err := app.models.GameGenres.GetMany(data.QueryOptions{Filters: []data.Filter{boolFilter("is_active", input.IsActive)}, BypassPagination: true})
	if err != nil {
		return app.ErrInternalServer(err, "[dashboardGetStatistikHandler] failed to get game genres", ctx.Request())
	}
	gameGenres = filterGameGenresByDate(gameGenres, startTime, endTime)

	games, _, err := app.models.Games.GetMany(data.QueryOptions{Filters: []data.Filter{boolFilter("is_active", input.IsActive)}, BypassPagination: true})
	if err != nil {
		return app.ErrInternalServer(err, "[dashboardGetStatistikHandler] failed to get games", ctx.Request())
	}
	games = filterGamesByDate(games, startTime, endTime)

	productCategories, _, err := app.models.ProductCategories.GetMany(data.QueryOptions{Filters: []data.Filter{boolFilter("is_active", input.IsActive)}, BypassPagination: true})
	if err != nil {
		return app.ErrInternalServer(err, "[dashboardGetStatistikHandler] failed to get product categories", ctx.Request())
	}
	productCategories = filterProductCategoriesByDate(productCategories, startTime, endTime)

	productProviders, _, err := app.models.ProductProviders.GetMany(data.QueryOptions{Filters: []data.Filter{boolFilter("is_active", input.IsActive)}, BypassPagination: true})
	if err != nil {
		return app.ErrInternalServer(err, "[dashboardGetStatistikHandler] failed to get product providers", ctx.Request())
	}
	productProviders = filterProductProvidersByDate(productProviders, startTime, endTime)

	products, _, err := app.models.Products.GetMany(data.QueryOptions{Filters: []data.Filter{boolFilter("is_active", input.IsActive)}, BypassPagination: true})
	if err != nil {
		return app.ErrInternalServer(err, "[dashboardGetStatistikHandler] failed to get products", ctx.Request())
	}
	products = filterProductsByDate(products, startTime, endTime)

	paymentMethodCategories, _, err := app.models.PaymentMethodCategories.GetMany(data.QueryOptions{Filters: []data.Filter{boolFilter("is_active", input.IsActive)}, BypassPagination: true})
	if err != nil {
		return app.ErrInternalServer(err, "[dashboardGetStatistikHandler] failed to get payment method categories", ctx.Request())
	}
	paymentMethodCategories = filterPaymentMethodCategoriesByDate(paymentMethodCategories, startTime, endTime)

	paymentMethodFilters := []data.Filter{boolFilter("is_active", input.IsActive)}
	if input.PaymentProvider != "" {
		paymentMethodFilters = append(paymentMethodFilters, data.Filter{Field: "provider", Operator: "=", Value: data.PaymentMethodProvider(input.PaymentProvider)})
	}
	paymentMethods, _, err := app.models.PaymentMethods.GetMany(data.QueryOptions{Filters: paymentMethodFilters, BypassPagination: true})
	if err != nil {
		return app.ErrInternalServer(err, "[dashboardGetStatistikHandler] failed to get payment methods", ctx.Request())
	}
	paymentMethods = filterPaymentMethodsByDate(paymentMethods, startTime, endTime)

	orderFilters := []data.Filter{boolFilter("is_active", input.IsActive)}
	if input.OrderStatus != "" {
		orderFilters = append(orderFilters, data.Filter{Field: "status", Operator: "=", Value: data.OrderStatus(input.OrderStatus)})
	}
	if input.OrderProvider != "" {
		orderFilters = append(orderFilters, data.Filter{Field: "provider", Operator: "=", Value: input.OrderProvider})
	}
	orders, _, err := app.models.Orders.GetMany(data.QueryOptions{Filters: orderFilters, BypassPagination: true})
	if err != nil {
		return app.ErrInternalServer(err, "[dashboardGetStatistikHandler] failed to get orders", ctx.Request())
	}
	orders = filterOrdersByDateAndPaymentProvider(orders, startTime, endTime, input.PaymentProvider)

	topupFilters := []data.Filter{boolFilter("is_active", input.IsActive)}
	if input.TopupStatus != "" {
		topupFilters = append(topupFilters, data.Filter{Field: "status", Operator: "=", Value: data.TopupStatus(input.TopupStatus)})
	}
	if input.PaymentProvider != "" {
		topupFilters = append(topupFilters, data.Filter{Field: "provider", Operator: "=", Value: input.PaymentProvider})
	}
	topups, _, err := app.models.Topups.GetMany(data.QueryOptions{Filters: topupFilters, BypassPagination: true})
	if err != nil {
		return app.ErrInternalServer(err, "[dashboardGetStatistikHandler] failed to get topups", ctx.Request())
	}
	topups = filterTopupsByDate(topups, startTime, endTime)

	response := envelope{
		"filters": envelope{
			"from":             startTime,
			"to":               endTime,
			"is_active":        input.IsActive,
			"payment_provider": input.PaymentProvider,
			"order_provider":   input.OrderProvider,
			"order_status":     input.OrderStatus,
			"topup_status":     input.TopupStatus,
		},
		"summary": envelope{
			"users": envelope{
				"total":    len(users),
				"active":   countItems(users, func(u *data.User) bool { return u.IsActive }),
				"verified": countItems(users, func(u *data.User) bool { return u.Verified }),
				"inactive": countItems(users, func(u *data.User) bool { return !u.IsActive }),
			},
			"roles": envelope{
				"total":    len(roles),
				"active":   countItems(roles, func(r *data.Role) bool { return r.IsActive }),
				"inactive": countItems(roles, func(r *data.Role) bool { return !r.IsActive }),
			},
			"games": envelope{
				"total":    len(games),
				"active":   countItems(games, func(g *data.Game) bool { return g.IsActive }),
				"inactive": countItems(games, func(g *data.Game) bool { return !g.IsActive }),
			},
			"game_categories": envelope{
				"total":    len(gameCategories),
				"active":   countItems(gameCategories, func(gc *data.GameCategory) bool { return gc.IsActive }),
				"inactive": countItems(gameCategories, func(gc *data.GameCategory) bool { return !gc.IsActive }),
			},
			"game_genres": envelope{
				"total":    len(gameGenres),
				"active":   countItems(gameGenres, func(gg *data.GameGenre) bool { return gg.IsActive }),
				"inactive": countItems(gameGenres, func(gg *data.GameGenre) bool { return !gg.IsActive }),
			},
			"product_categories": envelope{
				"total":    len(productCategories),
				"active":   countItems(productCategories, func(pc *data.ProductCategory) bool { return pc.IsActive }),
				"inactive": countItems(productCategories, func(pc *data.ProductCategory) bool { return !pc.IsActive }),
			},
			"product_providers": envelope{
				"total":    len(productProviders),
				"active":   countItems(productProviders, func(pp *data.ProductProvider) bool { return pp.IsActive }),
				"inactive": countItems(productProviders, func(pp *data.ProductProvider) bool { return !pp.IsActive }),
			},
			"products": envelope{
				"total":    len(products),
				"active":   countItems(products, func(p *data.Product) bool { return p.IsActive }),
				"inactive": countItems(products, func(p *data.Product) bool { return !p.IsActive }),
			},
			"payment_method_categories": envelope{
				"total":    len(paymentMethodCategories),
				"active":   countItems(paymentMethodCategories, func(pmc *data.PaymentMethodCategory) bool { return pmc.IsActive }),
				"inactive": countItems(paymentMethodCategories, func(pmc *data.PaymentMethodCategory) bool { return !pmc.IsActive }),
			},
			"payment_methods": envelope{
				"total":    len(paymentMethods),
				"active":   countItems(paymentMethods, func(pm *data.PaymentMethod) bool { return pm.IsActive }),
				"inactive": countItems(paymentMethods, func(pm *data.PaymentMethod) bool { return !pm.IsActive }),
				"provider": envelope{
					"manual": countItems(paymentMethods, func(pm *data.PaymentMethod) bool { return pm.Provider == data.PaymentMethodProviderManual }),
					"duitku": countItems(paymentMethods, func(pm *data.PaymentMethod) bool { return pm.Provider == data.PaymentMethodProviderDuitku }),
					"other":  countItems(paymentMethods, func(pm *data.PaymentMethod) bool { return pm.Provider == data.PaymentMethodProviderOther }),
				},
			},
			"orders": envelope{
				"total":        len(orders),
				"active":       countItems(orders, func(o *data.Order) bool { return o.IsActive }),
				"inactive":     countItems(orders, func(o *data.Order) bool { return !o.IsActive }),
				"pending":      countItems(orders, func(o *data.Order) bool { return o.Status == data.OrderStatusPending }),
				"processing":   countItems(orders, func(o *data.Order) bool { return o.Status == data.OrderStatusProcessing }),
				"success":      countItems(orders, func(o *data.Order) bool { return o.Status == data.OrderStatusSuccess }),
				"failed":       countItems(orders, func(o *data.Order) bool { return o.Status == data.OrderStatusFailed }),
				"cancelled":    countItems(orders, func(o *data.Order) bool { return o.Status == data.OrderStatusCancelled }),
				"gross_amount": sumOrderAmount(orders, func(o *data.Order) bool { return true }),
				"paid_amount":  sumOrderAmount(orders, func(o *data.Order) bool { return o.OrderPayment != nil && o.OrderPayment.PaidAt != nil }),
				"provider": envelope{
					"manual": countItems(orders, func(o *data.Order) bool {
						return o.OrderPaymentMethod != nil && o.OrderPaymentMethod.Provider == data.PaymentMethodProviderManual
					}),
					"duitku": countItems(orders, func(o *data.Order) bool {
						return o.OrderPaymentMethod != nil && o.OrderPaymentMethod.Provider == data.PaymentMethodProviderDuitku
					}),
					"other": countItems(orders, func(o *data.Order) bool {
						return o.OrderPaymentMethod != nil && o.OrderPaymentMethod.Provider == data.PaymentMethodProviderOther
					}),
				},
			},
			"topups": envelope{
				"total":        len(topups),
				"active":       countItems(topups, func(t *data.Topup) bool { return t.IsActive }),
				"inactive":     countItems(topups, func(t *data.Topup) bool { return !t.IsActive }),
				"pending":      countItems(topups, func(t *data.Topup) bool { return t.Status == data.TopupStatusPending }),
				"success":      countItems(topups, func(t *data.Topup) bool { return t.Status == data.TopupStatusSuccess }),
				"cancelled":    countItems(topups, func(t *data.Topup) bool { return t.Status == data.TopupStatusCancelled }),
				"gross_amount": sumTopupAmount(topups, func(t *data.Topup) bool { return true }),
				"paid_amount":  sumTopupAmount(topups, func(t *data.Topup) bool { return t.TopupPayment != nil && t.TopupPayment.PaidAt != nil }),
				"provider": envelope{
					"manual": countItems(topups, func(t *data.Topup) bool {
						return t.TopupPaymentMethod != nil && t.TopupPaymentMethod.Provider == data.PaymentMethodProviderManual
					}),
					"duitku": countItems(topups, func(t *data.Topup) bool {
						return t.TopupPaymentMethod != nil && t.TopupPaymentMethod.Provider == data.PaymentMethodProviderDuitku
					}),
					"other": countItems(topups, func(t *data.Topup) bool {
						return t.TopupPaymentMethod != nil && t.TopupPaymentMethod.Provider == data.PaymentMethodProviderOther
					}),
				},
			},
		},
	}

	return ctx.JSON(http.StatusOK, response)
}

func boolFilter(field string, value *bool) data.Filter {
	if value == nil {
		return data.Filter{}
	}

	return data.Filter{Field: field, Operator: "=", Value: *value}
}

func parseDashboardStatistikBoundary(value string, endOfDay bool) (*time.Time, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil, nil
	}

	layouts := []string{time.RFC3339, "2006-01-02"}
	for _, layout := range layouts {
		parsed, err := time.Parse(layout, trimmed)
		if err != nil {
			continue
		}

		if layout == "2006-01-02" {
			if endOfDay {
				parsed = parsed.Add(24*time.Hour - time.Nanosecond)
			}
			parsed = parsed.UTC()
		}

		return &parsed, nil
	}

	return nil, fmt.Errorf("invalid date format: %s", trimmed)
}

func withinDashboardStatistikRange(t time.Time, startTime, endTime *time.Time) bool {
	if startTime != nil && t.Before(*startTime) {
		return false
	}
	if endTime != nil && t.After(*endTime) {
		return false
	}
	return true
}

func countItems[T any](items []*T, match func(*T) bool) int {
	count := 0
	for _, item := range items {
		if item != nil && match(item) {
			count++
		}
	}
	return count
}

func sumOrderAmount(items []*data.Order, match func(*data.Order) bool) int64 {
	var total int64
	for _, item := range items {
		if item == nil || !match(item) || item.OrderPayment == nil {
			continue
		}
		total += int64(item.OrderPayment.TotalAmount)
	}
	return total
}

func sumTopupAmount(items []*data.Topup, match func(*data.Topup) bool) int64 {
	var total int64
	for _, item := range items {
		if item == nil || !match(item) || item.TopupPayment == nil {
			continue
		}
		total += int64(item.TopupPayment.TotalAmount)
	}
	return total
}

func filterUsersByDate(items []*data.User, startTime, endTime *time.Time) []*data.User {
	return filterByDate(items, startTime, endTime, func(item *data.User) time.Time { return item.CreatedAt })
}

func filterRolesByDate(items []*data.Role, startTime, endTime *time.Time) []*data.Role {
	return filterByDate(items, startTime, endTime, func(item *data.Role) time.Time { return item.CreatedAt })
}

func filterPermissionsByDate(items []*data.Permission, startTime, endTime *time.Time) []*data.Permission {
	return filterByDate(items, startTime, endTime, func(item *data.Permission) time.Time { return item.CreatedAt })
}

func filterGameCategoriesByDate(items []*data.GameCategory, startTime, endTime *time.Time) []*data.GameCategory {
	return filterByDate(items, startTime, endTime, func(item *data.GameCategory) time.Time { return item.CreatedAt })
}

func filterGameGenresByDate(items []*data.GameGenre, startTime, endTime *time.Time) []*data.GameGenre {
	return filterByDate(items, startTime, endTime, func(item *data.GameGenre) time.Time { return item.CreatedAt })
}

func filterGamesByDate(items []*data.Game, startTime, endTime *time.Time) []*data.Game {
	return filterByDate(items, startTime, endTime, func(item *data.Game) time.Time { return item.CreatedAt })
}

func filterProductCategoriesByDate(items []*data.ProductCategory, startTime, endTime *time.Time) []*data.ProductCategory {
	return filterByDate(items, startTime, endTime, func(item *data.ProductCategory) time.Time { return item.CreatedAt })
}

func filterProductProvidersByDate(items []*data.ProductProvider, startTime, endTime *time.Time) []*data.ProductProvider {
	return filterByDate(items, startTime, endTime, func(item *data.ProductProvider) time.Time { return item.CreatedAt })
}

func filterProductsByDate(items []*data.Product, startTime, endTime *time.Time) []*data.Product {
	return filterByDate(items, startTime, endTime, func(item *data.Product) time.Time { return item.CreatedAt })
}

func filterPaymentMethodCategoriesByDate(items []*data.PaymentMethodCategory, startTime, endTime *time.Time) []*data.PaymentMethodCategory {
	return filterByDate(items, startTime, endTime, func(item *data.PaymentMethodCategory) time.Time { return item.CreatedAt })
}

func filterPaymentMethodsByDate(items []*data.PaymentMethod, startTime, endTime *time.Time) []*data.PaymentMethod {
	return filterByDate(items, startTime, endTime, func(item *data.PaymentMethod) time.Time { return item.CreatedAt })
}

func filterOrdersByDateAndPaymentProvider(items []*data.Order, startTime, endTime *time.Time, paymentProvider string) []*data.Order {
	return filterByDate(items, startTime, endTime, func(item *data.Order) time.Time { return item.CreatedAt }, func(item *data.Order) bool {
		if paymentProvider == "" {
			return true
		}
		return item.OrderPaymentMethod != nil && string(item.OrderPaymentMethod.Provider) == paymentProvider
	})
}

func filterTopupsByDate(items []*data.Topup, startTime, endTime *time.Time) []*data.Topup {
	return filterByDate(items, startTime, endTime, func(item *data.Topup) time.Time { return item.CreatedAt })
}

func filterByDate[T any](items []*T, startTime, endTime *time.Time, getCreatedAt func(*T) time.Time, extraPredicates ...func(*T) bool) []*T {
	filtered := make([]*T, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		if !withinDashboardStatistikRange(getCreatedAt(item), startTime, endTime) {
			continue
		}
		passed := true
		for _, predicate := range extraPredicates {
			if !predicate(item) {
				passed = false
				break
			}
		}
		if !passed {
			continue
		}
		filtered = append(filtered, item)
	}
	return filtered
}
