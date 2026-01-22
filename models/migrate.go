package models

func Migrate() {
	_, err := DB.Exec(`
	CREATE TABLE IF NOT EXISTS cameras (
		id TEXT PRIMARY KEY,
		name TEXT,
		rtsp_url TEXT,
		status TEXT
	);
	CREATE TABLE IF NOT EXISTS recordings (
		id TEXT PRIMARY KEY,
		camera_id TEXT,
		start_time TIMESTAMP,
		end_time TIMESTAMP,
		file_path TEXT
	);
	`)
	if err != nil {
		panic(err)
	}
}
