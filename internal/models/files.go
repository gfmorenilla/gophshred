package models

import (
	"database/sql"
	"errors"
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

	stmt := `INSERT INTO files(token,file_Name,file_Path,created,expires,autodestroy)
	VALUES (?,?,?, UTC_TIMESTAMP(),DATE_ADD(UTC_TIMESTAMP(),INTERVAL ? DAY),?)`

	result, err := m.DB.Exec(stmt, token, fileName, filePath, expires, autodestroy)
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

// devuelve el archivo del cual se busque su token.
func (m *FileModel) Get(token string) (File, error) {

	query := `SELECT id,token,file_name,file_path,created,expires,autodestroy from files where token = ?`

	row := m.DB.QueryRow(query, token)

	var f File
	err := row.Scan(&f.ID, &f.Token, &f.FileName, &f.FilePath, &f.Created, &f.Expires, &f.Autodestroy)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return File{}, ErrNoRecord
		}
		return File{}, err
	}
	//  Comprobación de seguridad para saber si ha caducado
	if time.Now().After(f.Expires) {
		return File{}, ErrNoRecord // Si ha caducado, devolvemos un error de "no encontrado"
	}
	return f, nil
}

// devuelve los 10 ultimos creados
func (m *FileModel) Latest() ([]File, error) {
	// Write the SQL statement we want to execute.
	stmt := `SELECT id, token, file_name, file_path, created,expires,autodestroy FROM files
WHERE expires > UTC_TIMESTAMP() ORDER BY id DESC LIMIT 10`
	// Use the Query() method on the connection pool to execute our
	// SQL statement. This returns a sql.Rows resultset containing the result of
	// our query.
	rows, err := m.DB.Query(stmt)
	if err != nil {
		return nil, err
	}
	// We defer rows.Close() to ensure the sql.Rows resultset is
	// always properly closed before the Latest() method returns. This defer
	// statement should come *after* you check for an error from the Query()
	// method. Otherwise, if Query() returns an error, you'll get a panic
	// trying to close a nil resultset.
	defer rows.Close()
	// Initialize an empty slice to hold the Snippet structs.
	var files []File
	// Use rows.Next to iterate through the rows in the resultset. This
	// prepares the first (and then each subsequent) row to be acted on by the
	// rows.Scan() method. If iteration over all the rows completes then the
	// resultset automatically closes itself and frees-up the underlying
	// database connection.
	for rows.Next() {
		// Create a new zeroed Snippet struct.
		var f File
		// Use rows.Scan() to copy the values from each field in the row to the
		// new Snippet object that we created. Again, the arguments to row.Scan()
		// must be pointers to the place you want to copy the data into, and the
		// number of arguments must be exactly the same as the number of
		// columns returned by your statement.
		err = rows.Scan(&f.ID, &f.Token, &f.FileName, &f.FilePath, &f.Created, &f.Expires, &f.Autodestroy)
		if err != nil {
			return nil, err
		}
		// Append it to the slice of snippets.
		files = append(files, f)
	}
	// When the rows.Next() loop has finished we call rows.Err() to retrieve any
	// error that was encountered during the iteration. It's important to
	// call this - don't assume that a successful iteration was completed
	// over the whole resultset.
	if err = rows.Err(); err != nil {
		return nil, err
	}
	// If everything went OK then return the Snippets slice.
	return files, nil
}
