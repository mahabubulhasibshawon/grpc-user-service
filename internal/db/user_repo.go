package db

import (
	"database/sql"
	"fmt"

	pb "github.com/mahabubulhasibshawon/grpc-user-service/proto"
)

type UserRepo struct {
	DB *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{DB: db}
}

func (r *UserRepo) CreateUser(u *pb.CreateUserRequest) (*pb.User, error) {
	var id int64
	err := r.DB.QueryRow(`
		INSERT INTO users (name, email, password)
		VALUES ($1, $2, $3) RETURNING id
	`, u.Name, u.Email, u.Password).Scan(&id)
	if err != nil {
		return nil, err
	}
	return &pb.User{
		Id:       id,
		Name:     u.Name,
		Email:    u.Email,
		Password: u.Password,
	}, nil
}

func (r *UserRepo) GetUser(id int64) (*pb.User, error) {
	user := &pb.User{}
	row := r.DB.QueryRow(`SELECT id, name, email, password FROM users WHERE id = $1`, id)
	err := row.Scan(&user.Id, &user.Name, &user.Email, &user.Password)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserRepo) ListUsers() ([]*pb.User, error) {
	rows, err := r.DB.Query(`SELECT id, name, email, password FROM users`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*pb.User
	for rows.Next() {
		var u pb.User
		if err := rows.Scan(&u.Id, &u.Name, &u.Email, &u.Password); err != nil {
			return nil, err
		}
		users = append(users, &u)
	}
	return users, nil
}
