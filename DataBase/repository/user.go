package repository

import (
	"context"
	"database/sql"
	"example/DataBase/models"

	"golang.org/x/crypto/bcrypt"
)

type UserRepository interface {
	InsertUserProfile(name, email, password, avatar string) (int64, error)
	GetUserProfileByEmail(email string) (*models.User, error)
	GetUser() ([]models.User, error)
}

type SQLUserRepository struct {
	db *sql.DB
}

func NewSQLUserRepository(db *sql.DB) UserRepository {
	return &SQLUserRepository{
		db: db,
	}
}

func (r *SQLUserRepository) InsertUserProfile(name, email, password, avatar string) (int64, error){
	db := r.db
	context := context.Background()
	tx, err := db.BeginTx(context, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	userSt , err := tx.PrepareContext(context, `INSERT INTO users (name, email, hashed_password) VALUES (?, ?, ?)`)
	if err != nil {
		return 0, err
	}
	defer userSt.Close()
	hashed_password, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}
	res, err := userSt.ExecContext(context, name, email, hashed_password)
	if(err != nil){
		return 0, err
	}

	userId, err := res.LastInsertId()
	if(err != nil){
		return 0, err
	}

	profileSt, err := tx.PrepareContext(context, `INSERT INTO PROFILE (user_id, avatar) VALUES (?, ?)`)
	if(err != nil){
		txErr := tx.Rollback()
		if(txErr != nil) {
			return 0, err
		}
		return 0, err
	}

	defer profileSt.Close()

	res,err = profileSt.ExecContext(context, userId, avatar)
	if(err != nil){
		txErr := tx.Rollback()
		if(txErr != nil) {
			return 0, err
		}
		return 0, err
	}

	err = tx.Commit()
	if err != nil {
		return 0, err
	}

	return res.LastInsertId()
}

func (r *SQLUserRepository) GetUserProfileByEmail(email string) (*models.User, error){
	db := r.db
	query := `
        SELECT 
            u.id, u.name, u.email, u.hashed_password, u.created_at,
            p.user_id, p.avatar, p.created_at
        FROM users u
        INNER JOIN PROFILE p ON u.id = p.user_id
        WHERE u.email = ?
    `

    res := db.QueryRowContext(context.Background(), query, email)

    var u models.User

    err := res.Scan(
        &u.Id,
        &u.Name,
        &u.Email,
        &u.Hashed_password,
        &u.Created_at,
        &u.Profile.UserId,
        &u.Profile.Avatar,
        &u.Profile.Created_at,
    )

    if err != nil {
        return nil, err
    }

    return &u, nil
}

func (r *SQLUserRepository) GetUser() ([]models.User, error){
	db := r.db
	query := "SELECT * FROM users"

	row, err := db.Query(query)
	if (err != nil) {
		return nil, err
	} 
	defer row.Close()

	var users []models.User
	if err := row.Err(); err != nil{
		return nil, err
	}

	for row.Next() {
		var user models.User
		if err := row.Scan(&user.Id, &user.Name, &user.Email, &user.Hashed_password, &user.Created_at); err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}