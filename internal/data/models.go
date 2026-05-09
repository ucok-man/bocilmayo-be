package data

import (
	"database/sql"
	"errors"
	"time"
)

var (
	ErrRecordNotFound       = errors.New("record not found")
	ErrEditConflict         = errors.New("edit conflict")
	ErrDuplicateUsername    = errors.New("duplicate username")
	ErrDuplicatePhoneNumber = errors.New("duplicate phone number")
	ErrDuplicateGameSlug    = errors.New("duplicate game slug")
	ErrDuplicateRole        = errors.New("duplicate role")
	ErrNotPermittedToUpdate = errors.New("you do not have permission to update this record")
	ErrDuplicateFAQ         = errors.New("duplicate faq")
	ErrInsufficientBalance  = errors.New("insufficient balance")
)

type UserModeler interface {
	InsertOne(user *User) error
	GetOneByID(id int64) (*User, error)
	GetOneByUsername(username string) (*User, error)
	GetOneByPhoneNumber(phoneNumber, countryCode string) (*User, error)
	GetOneForToken(scope Scope, tokenValue string) (*User, error)
	GetMany(params QueryOptions) ([]*User, Metadata, error)
	GetManyForRole(roleID int64) ([]*User, error)
	AddBalance(id int64, amount int64) error
	DeductBalance(id int64, amount int64) error
	UpdateOne(user *User) error
	DeleteOneSoft(id int64) error
	RestoreOneSoft(id int64) error
}

type TokenModeler interface {
	NewOTPToken(userID int64, ttl time.Duration, scope Scope) (*Token, error)
	NewRandomToken(userID int64, ttl time.Duration, scope Scope) (*Token, error)
	InsertOne(token *Token) error
	DeleteManyForUser(scope Scope, userID int64) error
	GetOneForUser(scope Scope, userID int64, tokenValue string) (*Token, error)
	GetOneByValue(scope Scope, tokenValue string) (*Token, error)
	GetManyForUser(scope Scope, userID int64) ([]*Token, error)
}

type PermissionModeler interface {
	HasPermission(target PermissionType, role []*Role) (bool, error)
	HasAnyPermission(targets []PermissionType, role []*Role) (bool, error)
	GetOneByID(id int64) (*Permission, error)
	GetMany(params QueryOptions) ([]*Permission, error)
	GetManyForRole(roleId int64) ([]*Permission, error)
	AssignManyForRole(roleID int64, permissionIDs []int64) error
	ReplaceManyForRole(roleID int64, permissionIDs []int64) error
}

type RoleModeler interface {
	InsertOne(role *Role) error
	GetMany(params QueryOptions) ([]*Role, error)
	GetManyForUser(userId int64) ([]*Role, error)
	GetOneByID(id int64) (*Role, error)
	GetOneByName(name RoleType) (*Role, error)
	UpdateOne(role *Role) error
	DeleteOneSoft(id int64) error
	RestoreOneSoft(id int64) error
	AssignOneForUser(userId int64, roleID int64) error
	ReplaceManyForUser(userID int64, roleIDs []int64) error
}

type GameModeler interface {
	InsertOne(game *Game) error
	GetOneByID(id int64) (*Game, error)
	GetMany(params QueryOptions) ([]*Game, Metadata, error)
	GetOneForProduct(productID int64) (*Game, error)
	UpdateOne(game *Game) error
	DeleteOneSoft(id int64) error
	RestoreOneSoft(id int64) error
}

type GameCategoryModeler interface {
	InsertOne(category *GameCategory) error
	GetOneByID(id int64) (*GameCategory, error)
	GetMany(params QueryOptions) ([]*GameCategory, error)
	GetManyForGame(gameID int64) ([]*GameCategory, error)
	AssignManyForGame(gameID int64, categoryIDs []int64) error
	ReplaceManyForGame(gameID int64, categoryIDs []int64) error
	UpdateOne(category *GameCategory) error
	DeleteOneSoft(id int64) error
	RestoreOneSoft(id int64) error
}

type GameGenreModeler interface {
	InsertOne(genre *GameGenre) error
	GetOneByID(id int64) (*GameGenre, error)
	GetMany(params QueryOptions) ([]*GameGenre, error)
	GetManyForGame(gameID int64) ([]*GameGenre, error)
	AssignManyForGame(gameID int64, genreIDs []int64) error
	ReplaceManyForGame(gameID int64, genreIDs []int64) error
	UpdateOne(genre *GameGenre) error
	DeleteOneSoft(id int64) error
	RestoreOneSoft(id int64) error
}

type ProductModeler interface {
	InsertOne(product *Product) error
	GetOneByID(id int64) (*Product, error)
	GetMany(params QueryOptions) ([]*Product, Metadata, error)
	GetManyForGame(gameID int64) ([]*Product, error)
	UpdateOne(product *Product) error
	DeleteOneSoft(id int64) error
	RestoreOneSoft(id int64) error
}

type ProductCategoryModeler interface {
	InsertOne(category *ProductCategory) error
	GetOneByID(id int64) (*ProductCategory, error)
	GetOneForProduct(productID int64) (*ProductCategory, error)
	GetMany(params QueryOptions) ([]*ProductCategory, Metadata, error)
	UpdateOne(category *ProductCategory) error
	DeleteOneSoft(id int64) error
	RestoreOneSoft(id int64) error
}

type ProductProviderModeler interface {
	InsertOne(provider *ProductProvider) error
	GetOneByID(id int64) (*ProductProvider, error)
	GetOneForProduct(productID int64) (*ProductProvider, error)
	GetMany(params QueryOptions) ([]*ProductProvider, Metadata, error)
	UpdateOne(provider *ProductProvider) error
	DeleteOneSoft(id int64) error
	RestoreOneSoft(id int64) error
}

type PaymentMethodCategoryModeler interface {
	InsertOne(category *PaymentMethodCategory) error
	GetOneByID(id int64) (*PaymentMethodCategory, error)
	GetOneForPaymentMethod(paymentMethodID int64) (*PaymentMethodCategory, error)
	GetMany(params QueryOptions) ([]*PaymentMethodCategory, Metadata, error)
	UpdateOne(category *PaymentMethodCategory) error
	DeleteOneSoft(id int64) error
	RestoreOneSoft(id int64) error
}

type PaymentMethodModeler interface {
	InsertOne(paymentMethod *PaymentMethod) error
	GetOneByID(id int64) (*PaymentMethod, error)
	GetManyByCode(code string) ([]*PaymentMethod, error)
	GetMany(params QueryOptions) ([]*PaymentMethod, Metadata, error)
	UpdateOne(paymentMethod *PaymentMethod) error
	DeleteOneSoft(id int64) error
	RestoreOneSoft(id int64) error
}

type BannerModeler interface {
	InsertOne(banner *Banner) error
	GetOneByID(id int64) (*Banner, error)
	GetMany(params QueryOptions) ([]*Banner, Metadata, error)
	UpdateOne(banner *Banner) error
	DeleteOneSoft(id int64) error
	RestoreOneSoft(id int64) error
}

type OrderModeler interface {
	InsertOne(order *Order) error
	GetOneByInvoice(invoice string) (*Order, error)
	GetMany(params QueryOptions) ([]*Order, Metadata, error)
	UpdateOne(order *Order) error
	DeleteOneSoft(id int64) error
	GetOneByID(id int64) (*Order, error)
	GetOneOwnByID(id int64, userID int64) (*Order, error)
	AppendLog(orderID int64, log string) error
	RestoreOneSoft(id int64) error
}

type TopupModeler interface {
	InsertOne(topup *Topup) error
	GetOneByInvoice(invoice string) (*Topup, error)
	GetMany(params QueryOptions) ([]*Topup, Metadata, error)
	UpdateOne(topup *Topup) error
	DeleteOneSoft(id int64) error
	RestoreOneSoft(id int64) error
	GetOneByID(id int64) (*Topup, error)
	GetOneOwnByID(id int64, userID int64) (*Topup, error)
	AppendLog(topupID int64, log string) error
}

type FAQModeler interface {
	InsertOne(faq *FAQ) error
	GetMany(params QueryOptions) ([]*FAQ, Metadata, error)
	UpdateOne(faq *FAQ) error
	DeleteOneSoft(id int64) error
	RestoreOneSoft(id int64) error
	GetOneByID(id int64) (*FAQ, error)
}

type FAQCategoryModeler interface {
	InsertOne(category *FAQCategory) error
	GetOneByID(id int64) (*FAQCategory, error)
	GetMany(params QueryOptions) ([]*FAQCategory, Metadata, error)
	UpdateOne(category *FAQCategory) error
	DeleteOneSoft(id int64) error
	RestoreOneSoft(id int64) error
}

type LegalDocumentModeler interface {
	GetOneBySlug(slug string) (*LegalDocument, error)
	UpsertOne(document *LegalDocument) error
}

type Models struct {
	Users                   UserModeler
	Tokens                  TokenModeler
	Permissions             PermissionModeler
	Roles                   RoleModeler
	Games                   GameModeler
	GameCategories          GameCategoryModeler
	GameGenres              GameGenreModeler
	Products                ProductModeler
	ProductCategories       ProductCategoryModeler
	ProductProviders        ProductProviderModeler
	PaymentMethodCategories PaymentMethodCategoryModeler
	PaymentMethods          PaymentMethodModeler
	Banners                 BannerModeler
	Orders                  OrderModeler
	Topups                  TopupModeler
	FAQs                    FAQModeler
	FAQCategories           FAQCategoryModeler
	LegalDocuments          LegalDocumentModeler
}

func NewModels(db *sql.DB) *Models {
	m := &Models{}
	m.Users = UserModel{db: db, models: m}
	m.Tokens = TokenModel{db: db, models: m}
	m.Permissions = PermissionModel{db: db, models: m}
	m.Roles = RoleModel{db: db, models: m}
	m.Games = GameModels{db: db, models: m}
	m.GameCategories = GameCategoryModel{db: db, models: m}
	m.GameGenres = GameGenreModel{db: db, models: m}
	m.Products = ProductModel{db: db, models: m}
	m.ProductCategories = ProductCategoryModel{db: db, models: m}
	m.ProductProviders = ProductProviderModel{db: db, models: m}
	m.PaymentMethodCategories = PaymentMethodCategoryModel{db: db, models: m}
	m.PaymentMethods = PaymentMethodModel{db: db, models: m}
	m.Banners = BannerModel{db: db, models: m}
	m.Orders = OrderModel{db: db, models: m}
	m.Topups = TopupModel{db: db, models: m}
	m.FAQs = FAQModel{db: db, models: m}
	m.FAQCategories = FAQCategoryModel{db: db, models: m}
	m.LegalDocuments = LegalDocumentModel{db: db, models: m}
	return m
}
