package api

import (
	"encoding/json"
	"net/http"
	"time"
	"vmd/models"
	"vmd/storage"

	"github.com/golang-jwt/jwt/v5"
)

func CameraHandler(w http.ResponseWriter, r *http.Request) {
	// ...existing code...
	switch r.Method {
	case "GET":
		json.NewEncoder(w).Encode(models.GetCameras())
	case "POST":
		var cam models.Camera
		json.NewDecoder(r.Body).Decode(&cam)
		models.AddCamera(cam)
		w.WriteHeader(http.StatusCreated)
	case "DELETE":
		// expects ?id=camid
		id := r.URL.Query().Get("id")
		models.RemoveCamera(id)
		w.WriteHeader(http.StatusOK)
	}
}

func LiveStreamHandler(w http.ResponseWriter, r *http.Request) {
	// For demo: just returns RTSP URL
	id := r.URL.Query().Get("id")
	cam := models.GetCamera(id)
	if cam == nil {
		http.Error(w, "Camera not found", 404)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"rtsp_url": cam.RTSPURL})
}

func RecordingHandler(w http.ResponseWriter, r *http.Request) {
	// ...existing code...
	switch r.Method {
	case "GET":
		json.NewEncoder(w).Encode(storage.ListRecordings())
	}
}

func StartRecorderWorker() {
	go storage.RecorderLoop()
}

func AddDemoCameraHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	demoCam := models.Camera{
		ID:      "demo1",
		Name:    "Demo Camera",
		RTSPURL: "rtsp://184.72.239.149/vod/mp4:BigBuckBunny_115k.mov",
		Status:  "online",
	}
	models.AddCamera(demoCam)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(demoCam)
}

var jwtKey = []byte("your_secret_key")

type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type Claims struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

func AuthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var creds Credentials
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	// Demo: accept any username/password, assign "admin" role
	expirationTime := time.Now().Add(24 * time.Hour)
	claims := &Claims{
		Username: creds.Username,
		Role:     "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(jwtKey)
	if err != nil {
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"token": tokenString})
}

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tokenStr := r.Header.Get("Authorization")
		if tokenStr == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		claims := &Claims{}
		token, err := jwt.ParseWithClaims(tokenStr, claims, func(token *jwt.Token) (interface{}, error) {
			return jwtKey, nil
		})
		if err != nil || !token.Valid {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		// Optionally set claims in context for downstream handlers
		next(w, r)
	}
}
