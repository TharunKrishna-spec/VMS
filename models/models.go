package models

type Camera struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	RTSPURL string `json:"rtsp_url"`
	Status  string `json:"status"`
}

func AddCamera(cam Camera) {
	_, err := DB.Exec("INSERT INTO cameras (id, name, rtsp_url, status) VALUES ($1, $2, $3, $4) ON CONFLICT (id) DO UPDATE SET name=$2, rtsp_url=$3, status=$4",
		cam.ID, cam.Name, cam.RTSPURL, cam.Status)
	if err != nil {
		// handle error
	}
}

func RemoveCamera(id string) {
	DB.Exec("DELETE FROM cameras WHERE id=$1", id)
}

func GetCameras() []Camera {
	rows, err := DB.Query("SELECT id, name, rtsp_url, status FROM cameras")
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []Camera
	for rows.Next() {
		var c Camera
		rows.Scan(&c.ID, &c.Name, &c.RTSPURL, &c.Status)
		out = append(out, c)
	}
	return out
}

func GetCamera(id string) *Camera {
	row := DB.QueryRow("SELECT id, name, rtsp_url, status FROM cameras WHERE id=$1", id)
	var c Camera
	err := row.Scan(&c.ID, &c.Name, &c.RTSPURL, &c.Status)
	if err != nil {
		return nil
	}
	return &c
}
