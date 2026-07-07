# config.py - Konfigurasi Fitur & Hyperparameter Pipeline ML

# Daftar seluruh kolom yang dimuat dari database
SQL_COLUMNS = [
    'id', 'condition', 'min_order', 'price_shown', 'price_original', 
    'total_stock', 'wishlist_count', 'rating', 'rating_star_5', 
    'rating_star_4', 'rating_star_3', 'rating_star_2', 'rating_star_1', 
    'total_variants', 'shop_rating', 'shop_reviews'
]

# Daftar fitur akhir yang digunakan untuk pelatihan model
FEATURES = [
    'condition_val', 
    'min_order', 
    'total_stock', 
    'wishlist_count', 
    'rating', 
    'rating_star_5', 
    'rating_star_4', 
    'rating_star_3',
    'rating_star_2', 
    'rating_star_1', 
    'total_rating_count',
    'total_variants', 
    'shop_rating', 
    'shop_reviews'
]

# Fitur yang akan dinormalisasi menggunakan MinMaxScaler
NUMERIC_FEATURES_TO_SCALE = [
    'min_order', 
    'total_stock', 
    'wishlist_count', 
    'rating', 
    'rating_star_5', 
    'rating_star_4', 
    'rating_star_3',
    'rating_star_2', 
    'rating_star_1', 
    'total_rating_count',
    'total_variants', 
    'shop_rating', 
    'shop_reviews'
]

# Grid pencarian hyperparameter untuk GridSearchCV (Tuning XGBoost)
GRID_SEARCH_PARAMS = {
    'max_depth': [3, 4, 5],
    'learning_rate': [0.05, 0.1, 0.2],
    'n_estimators': [30, 50, 100],
    'subsample': [0.8, 1.0]
}
