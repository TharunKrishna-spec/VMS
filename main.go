package main

import (
	"log"
	"net/http"
	"vmd/api"
	"vmd/config"
	"vmd/models"
)

func main() {
	config.LoadEnv()
	models.InitDB()
	models.Migrate()
	go api.StartRecorderWorker() // background recording worker
	http.HandleFunc("/api/auth/login", api.AuthHandler)
	http.HandleFunc("/api/cameras", api.AuthMiddleware(api.CameraHandler))
	http.HandleFunc("/api/streams/live", api.AuthMiddleware(api.LiveStreamHandler))
	http.HandleFunc("/api/recordings", api.AuthMiddleware(api.RecordingHandler))
	http.HandleFunc("/api/demo-camera", api.AuthMiddleware(api.AddDemoCameraHandler))
	log.Println("VMS API server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
