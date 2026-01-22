package storage

import (
	"bytes"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"time"
	"vmd/models"
)

type Recording struct {
	ID        string    `json:"id"`
	CameraID  string    `json:"camera_id"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	FilePath  string    `json:"file_path"`
}

func RecorderLoop() {
	for {
		for _, cam := range models.GetCameras() {
			// Prepare output directory and file path
			dir := filepath.Join("recordings", cam.ID)
			if err := os.MkdirAll(dir, 0755); err != nil {
				log.Printf("Failed to create directory %s: %v", dir, err)
				continue
			}
			filename := time.Now().Format("20060102150405") + ".mp4"
			outPath := filepath.Join(dir, filename)

			var ffmpegOut bytes.Buffer
			// Use FFmpeg to record 10 seconds from the RTSP stream
			cmd := exec.Command(
				"ffmpeg",
				"-y", // overwrite output
				"-rtsp_transport", "tcp",
				"-i", cam.RTSPURL,
				"-t", "10",
				"-c", "copy",
				outPath,
			)
			cmd.Stdout = &ffmpegOut
			cmd.Stderr = &ffmpegOut
			err := cmd.Run()
			if err != nil {
				log.Printf("FFmpeg error for camera %s: %v\nFFmpeg output:\n%s", cam.ID, err, ffmpegOut.String())
				continue
			}

			rec := Recording{
				ID:        time.Now().Format("20060102150405") + "_" + cam.ID,
				CameraID:  cam.ID,
				StartTime: time.Now(),
				EndTime:   time.Now().Add(10 * time.Second),
				FilePath:  outPath,
			}
			_, err = models.DB.Exec("INSERT INTO recordings (id, camera_id, start_time, end_time, file_path) VALUES ($1, $2, $3, $4, $5)",
				rec.ID, rec.CameraID, rec.StartTime, rec.EndTime, rec.FilePath)
			if err != nil {
				log.Printf("DB error: %v", err)
			}
			log.Printf("Recorded %s for camera %s", rec.FilePath, cam.ID)
		}
		time.Sleep(15 * time.Second) // wait before next recording
	}
}

func ListRecordings() []Recording {
	rows, err := models.DB.Query("SELECT id, camera_id, start_time, end_time, file_path FROM recordings ORDER BY start_time DESC LIMIT 100")
	if err != nil {
		log.Printf("Error fetching recordings: %v", err)
		return nil
	}
	defer rows.Close()
	var out []Recording
	for rows.Next() {
		var r Recording
		if err := rows.Scan(&r.ID, &r.CameraID, &r.StartTime, &r.EndTime, &r.FilePath); err != nil {
			log.Printf("Error scanning row: %v", err)
			continue
		}
		out = append(out, r)
	}
	return out
}
