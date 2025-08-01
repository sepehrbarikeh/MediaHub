package dto



type Media struct {
	ID uint `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	FileName    string `json:"file_name"`
	FilePath    string `json:"file_path"`
	MimeType    string `json:"file_type"`
	UserID      uint   `json:"user_id"`
}

type UploadMedia struct {
	Title       string
	Description string
	FileName    string
	FilePath    string
	MimeType    string
}

type UpdateMedia struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	FileName    string `json:"file_name"`
	FilePath    string `json:"file_path"`
	MimeType    string `json:"mime_type"`
}

// type MediaListItem struct {
// 	ID          uint      `json:"id"`
// 	Title       string    `json:"title"`
// 	Description string    `json:"description"`
// 	FileName    string    `json:"file_name"`
// 	MimeType    string    `json:"mime_type"`
// 	UploadedAt  time.Time `json:"uploaded_at"`
// }

