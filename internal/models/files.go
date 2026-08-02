package models

import (
	"database/sql"
	"time"
)

type File struct {
	ID          int
	Token       string
	FileName    string
	FilePath    string
	Created     time.Time
	Expires     time.Time
	Autodestroy bool
}

type FileModel struct {
	DB *sql.DB
}

// inserta un nuevo archivo en la base de datos
func (m *FileModel) Insert(token string, fileName string, filePath string, expires int, autodestroy bool) (int, error) {
	return 0, nil
}

// devuelve el archivo del cual se busque su id.
func (m *FileModel) Get(token int) (File, error) {
	return File{}, nil
}

// devuelve los 10 ultimos creados
func (m *FileModel) Latest() ([]File, error) {
	return nil, nil
}
