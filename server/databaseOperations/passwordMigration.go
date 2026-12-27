package databaseOperations

import (
	"database/sql"
	"fmt"
	"main/smallFunctions"
)

const passwordHashLength = 60

// HashPlaintextPasswords replaces every plaintext password in the users table with its hash. It is safe to run again.
func HashPlaintextPasswords(db *sql.DB) error {
	plaintextPasswords, err := getPlaintextPasswords(db)
	if err != nil {
		return err
	}

	passwordHashes := make(map[int]string)
	for id, password := range plaintextPasswords {
		passwordHashes[id], err = smallFunctions.HashPassword(password)
		if err != nil {
			return fmt.Errorf("the password of user %d could not be hashed: %w", id, err)
		}
	}

	if err = widenPasswordColumn(db); err != nil {
		return err
	}

	for id, passwordHash := range passwordHashes {
		if _, err = db.Exec("UPDATE users SET password = ? WHERE id = ? AND password = ?", passwordHash, id, plaintextPasswords[id]); err != nil {
			return fmt.Errorf("the password hash of user %d could not be saved: %w", id, err)
		}
	}

	fmt.Printf("Hashed %d plaintext passwords\n", len(passwordHashes))
	return nil
}

func getPlaintextPasswords(db *sql.DB) (map[int]string, error) {
	rows, err := db.Query("SELECT id, password FROM users WHERE LENGTH(password) > 0")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	plaintextPasswords := make(map[int]string)
	for rows.Next() {
		var id int
		var password string
		if err = rows.Scan(&id, &password); err != nil {
			return nil, err
		}
		if !smallFunctions.IsPasswordHash(password) {
			plaintextPasswords[id] = password
		}
	}
	return plaintextPasswords, rows.Err()
}

func widenPasswordColumn(db *sql.DB) error {
	var length int
	var nullable string
	err := db.QueryRow("SELECT CHARACTER_MAXIMUM_LENGTH, IS_NULLABLE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'users' AND COLUMN_NAME = 'password'").Scan(&length, &nullable)
	if err != nil {
		return err
	}
	if length >= passwordHashLength {
		return nil
	}

	nullability := "NOT NULL"
	if nullable == "YES" {
		nullability = "NULL"
	}
	_, err = db.Exec(fmt.Sprintf("ALTER TABLE users MODIFY password VARCHAR(%d) %s", passwordHashLength, nullability))
	return err
}
