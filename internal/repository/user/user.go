package user

import (
	"VK_Teams_HRbot/internal/models"
	"context"
	"github.com/jackc/pgx/v5"
	"log"
)

type UserRepo struct {
	conn *pgx.Conn
}

func (r *UserRepo) CreateUser(ctx context.Context, user models.User) (int, error) {
	q := `INSERT INTO "user" (user_id, role, department_id) VALUES ($1, $2, $3)`
	if err := r.conn.QueryRow(ctx, q, user.UserId, user.Role, user.DepartmentId).Scan(&user.Id); err != nil {
		return 0, err
	}
	return user.Id, nil
}

func (r *UserRepo) GetUserByUserId(ctx context.Context, userId string) (*models.User, error) {
	q := `SELECT * FROM "user" WHERE user_id = $1 FETCH FIRST 1 ROWS ONLY`
	row, err := r.conn.Query(ctx, q, userId)
	if err != nil {
		return nil, err
	}
	defer row.Close()
	var user models.User
	for row.Next() {
		err = row.Scan(&user.Id, &user.UserId, &user.CreatedAt, &user.DepartmentId, &user.Role)
		if err != nil {
			log.Fatal(err)
			return nil, err
		}
	}
	return &user, nil
}

func NewUserRepo(conn *pgx.Conn) UserRepository {
	return &UserRepo{conn: conn}
}
