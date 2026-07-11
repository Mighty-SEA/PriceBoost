# train.py - Splitting, Tuning (GridSearchCV), Training & Evaluasi Model

import json
import numpy as np
import xgboost as xgb
from sklearn.model_selection import train_test_split, GridSearchCV
from sklearn.metrics import mean_absolute_error, mean_squared_error, mean_absolute_percentage_error
from .config import GRID_SEARCH_PARAMS

def train_and_evaluate(X, y):
    """Melatih model XGBoost menggunakan GridSearchCV (jika data cukup) dan mengevaluasi hasilnya"""
    n_samples = len(X)
    
    # 1. Tentukan strategi evaluasi berdasarkan ukuran dataset
    if n_samples >= 20:
        print(f"INFO: Ukuran dataset memadai ({n_samples} produk). Mengaktifkan Train-Test Split & GridSearchCV.")
        
        # Split data 80% training, 20% testing
        X_train, X_test, y_train, y_test = train_test_split(X, y, test_size=0.2, random_state=42)
        
        # Penyetelan Hyperparameter otomatis dengan GridSearchCV
        try:
            base_model = xgb.XGBRegressor(random_state=42)
            # Menggunakan 3-fold cross validation
            grid_search = GridSearchCV(
                estimator=base_model,
                param_grid=GRID_SEARCH_PARAMS,
                cv=3,
                scoring='r2',
                n_jobs=-1
            )
            grid_search.fit(X_train, y_train)
            
            # Gunakan model terbaik hasil tuning
            model = grid_search.best_estimator_
            best_params = grid_search.best_params_
            
            print(f"--- [GRIDSEARCHCV BEST PARAMETERS] ---")
            print(f"Best parameters: {best_params}")
            print(f"Best CV R^2 Score: {grid_search.best_score_:.4f}")
            print(f"--------------------------------------")
            
        except Exception as e:
            print(f"WARNING: GridSearchCV gagal ({str(e)}). Menggunakan default parameter.")
            model = xgb.XGBRegressor(n_estimators=50, max_depth=3, learning_rate=0.1, random_state=42)
            model.fit(X_train, y_train)
            
        # Prediksi pada Test Set untuk evaluasi model
        y_test_pred = model.predict(X_test)
        
        # Hitung metrik evaluasi
        mae = float(mean_absolute_error(y_test, y_test_pred))
        mse = float(mean_squared_error(y_test, y_test_pred))
        rmse = float(np.sqrt(mse))
        mape = float(mean_absolute_percentage_error(y_test, y_test_pred)) * 100.0
        r2 = float(model.score(X_test, y_test))
        
        # Latih ulang pada seluruh dataset untuk menghasilkan prediksi rentang harga akhir
        model.fit(X, y)
        y_final_pred = model.predict(X)
        
    else:
        # Fallback jika data sedikit (< 20 produk)
        print(f"WARNING: Jumlah produk terdaftar ({n_samples}) terlalu sedikit untuk GridSearchCV.")
        print(f"INFO: Menggunakan estimasi default XGBoost Regressor.")
        
        # Train & Evaluate langsung pada seluruh data (resubstitution)
        model = xgb.XGBRegressor(
            n_estimators=30,
            max_depth=3,
            learning_rate=0.1,
            random_state=42
        )
        model.fit(X, y)
        y_final_pred = model.predict(X)
        
        # Hitung metrik dasar pada training set
        mae = float(mean_absolute_error(y, y_final_pred))
        mse = float(mean_squared_error(y, y_final_pred))
        rmse = float(np.sqrt(mse))
        mape = float(mean_absolute_percentage_error(y, y_final_pred)) * 100.0
        r2 = float(model.score(X, y))

    # 2. Hitung 3 segmentasi harga wajar menggunakan nilai persentil distribusi prediksi
    low_price = float(np.percentile(y_final_pred, 25))
    optimal_price = float(np.percentile(y_final_pred, 50))
    high_price = float(np.percentile(y_final_pred, 75))
    
    # R² score disajikan sebagai confidence score (skala persen)
    confidence = max(10.0, min(99.0, (r2 * 100.0)))
    if np.isnan(confidence):
        confidence = 65.0
        
    # Ekstrak feature importances
    importances = {}
    try:
        raw_importances = model.feature_importances_.tolist()
        importances = dict(zip(X.columns, raw_importances))
    except Exception as e:
        print(f"WARNING: Gagal mengambil feature importances ({str(e)})")
        
    # Print out metrik evaluasi ke konsol agar terbaca di logs frontend
    print(f"--- [METRIK EVALUASI MODEL XGBOOST] ---")
    print(f"Jumlah Sampel Terolah (N): {n_samples}")
    print(f"MAE (Mean Absolute Error)  : Rp{mae:,.2f}")
    print(f"RMSE (Root Mean Sq. Error) : Rp{rmse:,.2f}")
    print(f"MAPE (Mean Abs. Pct. Error): {mape:.2f}%")
    print(f"R^2 Score (Koef. Determinasi): {r2:.4f}")
    print(f"---------------------------------------")
    print(f"FEATURE_IMPORTANCES_JSON: {json.dumps(importances)}")
    print(f"---------------------------------------")
    print(f"P25 (Harga Ekonomis)  : Rp{low_price:,.2f}")
    print(f"P50 (Harga Optimal)   : Rp{optimal_price:,.2f}")
    print(f"P75 (Harga Premium)   : Rp{high_price:,.2f}")
    print(f"Model Confidence      : {confidence:.2f}%")
    print(f"---------------------------------------")
    
    return low_price, optimal_price, high_price, confidence, importances
