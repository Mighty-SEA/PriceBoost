package db

import (
	"time"
)

// Session represents Tokopedia session cookies stored in the database
type Session struct {
	Key       string    `gorm:"primaryKey;column:key;type:varchar(50)" json:"key"`
	Cookies   string    `gorm:"column:cookies;type:jsonb;not null" json:"cookies"`
	UpdatedAt time.Time `gorm:"column:updated_at;type:timestamp with time zone;default:CURRENT_TIMESTAMP" json:"updated_at"`
}

// TableName overrides the table name for Session
func (Session) TableName() string {
	return "sessions"
}

// Shop represents a seller's shop info
type Shop struct {
	ID           string     `gorm:"primaryKey;column:id;type:varchar(50)" json:"id"`
	Name         string     `gorm:"column:name;type:varchar(255);not null" json:"name"`
	Domain       string     `gorm:"column:domain;type:varchar(255);not null" json:"domain"`
	City         string     `gorm:"column:city;type:varchar(255)" json:"city"`
	OpenedSince  *time.Time `gorm:"column:opened_since;type:date" json:"opened_since"`
	AvatarURL    string     `gorm:"column:avatar_url;type:text" json:"avatar_url"`
	Rating       float64    `gorm:"column:rating;type:numeric(3,2);default:0.0" json:"rating"`
	TotalReviews int        `gorm:"column:total_reviews;type:integer;default:0" json:"total_reviews"`
	CreatedAt    time.Time  `gorm:"column:created_at;type:timestamp with time zone;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"column:updated_at;type:timestamp with time zone;default:CURRENT_TIMESTAMP" json:"updated_at"`
}

// TableName overrides the table name for Shop
func (Shop) TableName() string {
	return "shops"
}

// Product represents the static product details
type Product struct {
	ID          string    `gorm:"primaryKey;column:id;type:varchar(50)" json:"id"`
	ShopID      string    `gorm:"column:shop_id;type:varchar(50)" json:"shop_id"`
	Shop        Shop      `gorm:"foreignKey:ShopID;constraint:OnDelete:CASCADE" json:"shop,omitempty"`
	Name        string    `gorm:"column:name;type:varchar(255);not null" json:"name"`
	URL         string    `gorm:"column:url;type:text;not null" json:"url"`
	Description string    `gorm:"column:description;type:text" json:"description"`
	Condition   string    `gorm:"column:condition;type:varchar(50);default:'Baru'" json:"condition"`
	MinOrder    int       `gorm:"column:min_order;type:integer;default:1" json:"min_order"`
	Category    string    `gorm:"column:category;type:varchar(255)" json:"category"`
	Etalase     string    `gorm:"column:etalase;type:varchar(255)" json:"etalase"`
	ImageURL    string    `gorm:"column:image_url;type:text" json:"image_url"`
	HasDetail     bool      `gorm:"column:has_detail;default:false" json:"has_detail"`
	FailureReason string    `gorm:"column:failure_reason;type:varchar(255)" json:"failure_reason"`
	PriceShown    float64   `gorm:"column:price_shown;type:numeric(12,2);default:0.0" json:"price_shown"`
	PriceOriginal float64   `gorm:"column:price_original;type:numeric(12,2);default:0.0" json:"price_original"`
	DiscountLabel string    `gorm:"column:discount_label;type:varchar(50)" json:"discount_label"`
	PromoLabel    string    `gorm:"column:promo_label;type:varchar(255)" json:"promo_label"`
	Rating        float64   `gorm:"column:rating;type:numeric(3,2);default:0.0" json:"rating"`
	CreatedAt     time.Time `gorm:"column:created_at;type:timestamp with time zone;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at;type:timestamp with time zone;default:CURRENT_TIMESTAMP" json:"updated_at"`
}

// TableName overrides the table name for Product
func (Product) TableName() string {
	return "products"
}

// ProductSnapshot represents the dynamic history of product metrics (prices, stock, ratings, etc.)
type ProductSnapshot struct {
	ID              uint      `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	ProductID       string    `gorm:"column:product_id;type:varchar(50);not null" json:"product_id"`
	Product         Product   `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE" json:"product,omitempty"`
	PriceShown      float64   `gorm:"column:price_shown;type:numeric(12,2);not null" json:"price_shown"`
	PriceOriginal   float64   `gorm:"column:price_original;type:numeric(12,2)" json:"price_original"`
	DiscountLabel   string    `gorm:"column:discount_label;type:varchar(50)" json:"discount_label"`
	PromoLabel      string    `gorm:"column:promo_label;type:varchar(255)" json:"promo_label"`
	TotalStock      int       `gorm:"column:total_stock;type:integer;default:0" json:"total_stock"`
	WishlistCount   int       `gorm:"column:wishlist_count;type:integer;default:0" json:"wishlist_count"`
	Rating          float64   `gorm:"column:rating;type:numeric(3,2);default:0.0" json:"rating"`
	RatingStar5     int       `gorm:"column:rating_star_5;type:integer;default:0" json:"rating_star_5"`
	RatingStar4     int       `gorm:"column:rating_star_4;type:integer;default:0" json:"rating_star_4"`
	RatingStar3     int       `gorm:"column:rating_star_3;type:integer;default:0" json:"rating_star_3"`
	RatingStar2     int       `gorm:"column:rating_star_2;type:integer;default:0" json:"rating_star_2"`
	RatingStar1     int       `gorm:"column:rating_star_1;type:integer;default:0" json:"rating_star_1"`
	TotalVariants   int       `gorm:"column:total_variants;type:integer;default:0" json:"total_variants"`
	MinVariantPrice  float64   `gorm:"column:min_variant_price;type:numeric(12,2)" json:"min_variant_price"`
	MaxVariantPrice  float64   `gorm:"column:max_variant_price;type:numeric(12,2)" json:"max_variant_price"`
	VariantsList     string    `gorm:"column:variants_list;type:text" json:"variants_list"`
	BatchID          *uint     `gorm:"column:batch_id" json:"batch_id"`
	ScrapedStartAt   time.Time `gorm:"column:scraped_start_at;type:timestamp with time zone" json:"scraped_start_at"`
	ScrapedEndAt     time.Time `gorm:"column:scraped_end_at;type:timestamp with time zone" json:"scraped_end_at"`
	ScrapedAt        time.Time `gorm:"column:scraped_at;type:timestamp with time zone;default:CURRENT_TIMESTAMP" json:"scraped_at"`
}

// TableName overrides the table name for ProductSnapshot
func (ProductSnapshot) TableName() string {
	return "product_snapshots"
}

// SearchKeyword represents unique search query keywords
type SearchKeyword struct {
	ID        uint      `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	Keyword   string    `gorm:"uniqueIndex;column:keyword;type:varchar(255);not null" json:"keyword"`
	CreatedAt time.Time `gorm:"column:created_at;type:timestamp with time zone;default:CURRENT_TIMESTAMP" json:"created_at"`
}

// TableName overrides the table name for SearchKeyword
func (SearchKeyword) TableName() string {
	return "search_keywords"
}

// ProductKeyword represents the junction table linking products to keywords
type ProductKeyword struct {
	ProductID string    `gorm:"primaryKey;column:product_id;type:varchar(50);not null" json:"product_id"`
	KeywordID uint      `gorm:"primaryKey;column:keyword_id;not null" json:"keyword_id"`
}

// TableName overrides the table name for ProductKeyword
func (ProductKeyword) TableName() string {
	return "product_keywords"
}

// ScrapeBatch represents a single batch operation for search or detail scraping
type ScrapeBatch struct {
	ID             uint       `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	BatchType      string     `gorm:"column:batch_type;type:varchar(50);not null" json:"batch_type"`
	TargetKeyword  string     `gorm:"column:target_keyword;type:varchar(255)" json:"target_keyword"`
	StartAt        time.Time  `gorm:"column:start_at;type:timestamp with time zone;not null" json:"start_at"`
	EndAt          *time.Time `gorm:"column:end_at;type:timestamp with time zone" json:"end_at"`
	TotalItems     int        `gorm:"column:total_items;default:0" json:"total_items"`
	ProcessedItems int        `gorm:"column:processed_items;default:0" json:"processed_items"`
	Status         string     `gorm:"column:status;type:varchar(20);default:'running'" json:"status"`
	ErrorMessage   string     `gorm:"column:error_message;type:text" json:"error_message"`
}

// TableName overrides the table name for ScrapeBatch
func (ScrapeBatch) TableName() string {
	return "scrape_batches"
}

// PriceRecommendation represents the AI-calculated price optimization results per keyword
type PriceRecommendation struct {
	ID              uint      `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	KeywordID       uint      `gorm:"uniqueIndex;column:keyword_id;not null" json:"keyword_id"`
	KeywordName     string    `gorm:"column:keyword_name;type:varchar(255);not null" json:"keyword_name"`
	LowPrice        float64   `gorm:"column:low_price;type:numeric(12,2);not null" json:"low_price"`
	OptimalPrice    float64   `gorm:"column:optimal_price;type:numeric(12,2);not null" json:"optimal_price"`
	HighPrice       float64   `gorm:"column:high_price;type:numeric(12,2);not null" json:"high_price"`
	ConfidenceScore    float64   `gorm:"column:confidence_score;type:numeric(5,2);default:0.0" json:"confidence_score"`
	FeatureImportances string    `gorm:"column:feature_importances;type:jsonb" json:"feature_importances"`
	LogOutput          string    `gorm:"column:log_output;type:text" json:"log_output"`
	UpdatedAt          time.Time `gorm:"column:updated_at;type:timestamp with time zone;default:CURRENT_TIMESTAMP" json:"updated_at"`
}

// TableName overrides the table name for PriceRecommendation
func (PriceRecommendation) TableName() string {
	return "price_recommendations"
}

// User represents application users with role-based access control (RBAC)
type User struct {
	ID           uint      `gorm:"primaryKey;autoIncrement;column:id" json:"id"`
	Username     string    `gorm:"uniqueIndex;column:username;type:varchar(255);not null" json:"username"`
	PasswordHash string    `gorm:"column:password_hash;type:varchar(255);not null" json:"-"`
	Role         string    `gorm:"column:role;type:varchar(50);not null;default:'user'" json:"role"` // 'super_admin', 'admin', 'user'
	CreatedAt    time.Time `gorm:"column:created_at;type:timestamp with time zone;default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at;type:timestamp with time zone;default:CURRENT_TIMESTAMP" json:"updated_at"`
}

// TableName overrides the table name for User
func (User) TableName() string {
	return "users"
}
